package consul

import (
	"log"
	"net"
	"strconv"
	"time"
	"uuid"

	"github.com/gedo4547/camgo/addresses"
	"github.com/gedo4547/camgo/cluster"
	"github.com/gedo4547/camgo/collections"
	"github.com/gedo4547/camgo/loops"

	"github.com/hashicorp/consul/api"
	consul "github.com/hashicorp/consul/api"
)

func NewConsulProvider(opt ConsulOptions, choose func(clusterId string, serviceId string) bool) *ConsulProvider {
	if opt.consulEndpoint == "" {
		panic("consul endpoint is null")
	}
	if opt.ttlms < 2*1000 {
		opt.ttlms = 2 * 1000
	}
	if opt.refreshms < 2*1000 {
		opt.refreshms = 2 * 1000
	}
	if opt.dcsams < 5*1000 {
		opt.dcsams = 5 * 1000
	}
	var clusterSet *collections.HashSet[string] = collections.NewHashSet[string]()
	if len(opt.clusters) != 0 {
		for _, v := range opt.clusters {
			clusterSet.TryAdd(v)
		}
	}
	return &ConsulProvider{
		consulEndpoint:      opt.consulEndpoint,
		refresh:             time.Duration(opt.refreshms) * time.Millisecond,
		ttl:                 time.Duration(opt.ttlms) * time.Millisecond,
		dcsa:                time.Duration(opt.dcsams) * time.Millisecond,
		clusterSet:          clusterSet,
		choose:              choose,
		entrieClusterCahce:  collections.NewHashSet[addresses.Address](),
		waitDelClusterCahce: collections.NewList[addresses.Address](),
	}
}

type ConsulProvider struct {
	consulEndpoint      string
	refresh             time.Duration
	ttl                 time.Duration
	dcsa                time.Duration
	clusterSet          *collections.HashSet[string]
	choose              func(clusterId string, serviceId string) bool
	getServiceLoop      *loops.TimeLoop
	ttlServiceLoop      *loops.TimeLoop
	master              cluster.ClusterMasterer
	client              *consul.Client
	serviceId           string
	checkID             string
	entrieClusterCahce  *collections.HashSet[addresses.Address]
	waitDelClusterCahce *collections.List[addresses.Address]
}

func (c *ConsulProvider) Start(bindEndpoint string, master cluster.ClusterMasterer) error {
	c.master = master

	client, err := c.createConsulClient()
	if err != nil {
		return err
	}
	c.client = client
	err = c.registerService(bindEndpoint)
	if err != nil {
		return err
	}
	if c.clusterSet.IsEmpty() {
		c.clusterSet.TryAdd(master.GetCurrentAddress().GetClusterId())
	}

	c.getServiceLoop = loops.NewTimeLoopDur(c.refresh)
	c.getServiceLoop.AddListener(func() { c.onServiceLoop() })
	c.ttlServiceLoop = loops.NewTimeLoopDur(c.ttl / 2)
	c.ttlServiceLoop.AddListener(func() { c.onTtlServiceLoop() })

	return nil
}

func (c *ConsulProvider) onServiceLoop() {
	c.entrieClusterCahce.Clear()
	for clusterId := range c.clusterSet.All() {
		entries, _, err := c.client.Health().Service(clusterId, "", true, nil)
		if err != nil {
			continue
		}
		if len(entries) == 0 {
			continue
		}
		for _, v := range entries {
			if len(v.Service.Tags) != 3 {
				continue
			}
			t_clusterId := v.Service.Tags[0]
			t_serviceId := v.Service.Tags[1]
			if t_clusterId == c.master.GetCurrentAddress().GetClusterId() &&
				t_serviceId == c.master.GetCurrentAddress().GetServiceId() {
				continue
			}
			addr := addresses.NewAddress(t_clusterId, t_serviceId)
			c.entrieClusterCahce.TryAdd(addr)
			if c.master.ContainsMember(addr) {
				continue
			}

			if c.choose(t_clusterId, t_serviceId) {
				uri := v.Service.Address + ":" + strconv.Itoa(v.Service.Port)
				addr := addresses.NewAddress(t_clusterId, t_serviceId)
				c.master.AddMember(addr, uri)
			}
		}
	}

	c.waitDelClusterCahce.Clear()
	for addr := range c.master.GetConnectedAddress() {
		if !c.entrieClusterCahce.Contains(addr) {
			c.waitDelClusterCahce.Add(addr)
		}
	}
	for _, addr := range c.waitDelClusterCahce.All() {
		c.master.DelMember(addr)
	}
}

func (c *ConsulProvider) onTtlServiceLoop() {
	err := c.client.Agent().UpdateTTL(c.checkID, "", api.HealthPassing)
	if err != nil {
		log.Printf("TTL heartbeat failed: %v", err)
	}
}

func (c *ConsulProvider) registerService(bindEndpoint string) error {

	ip, portStr, err := net.SplitHostPort(bindEndpoint)
	if err != nil {
		return err
	}
	// 将端口字符串转为整数
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return err
	}
	if err != nil {
		return err
	}
	t_serviceId := uuid.New().String()
	registration := &consul.AgentServiceRegistration{
		Name:    c.master.GetCurrentAddress().GetClusterId(),
		ID:      t_serviceId,
		Address: ip,
		Port:    port,
		Tags:    []string{c.master.GetCurrentAddress().GetClusterId(), c.master.GetCurrentAddress().GetServiceId(), "go"},
		Check: &consul.AgentServiceCheck{
			TTL:                            c.ttl.String(),
			DeregisterCriticalServiceAfter: c.dcsa.String(),
		},
	}
	if err := c.client.Agent().ServiceRegister(registration); err != nil {
		return err
	}
	c.serviceId = t_serviceId
	c.checkID = "service:" + t_serviceId
	return nil
}

func (c *ConsulProvider) createConsulClient() (*consul.Client, error) {
	config := consul.DefaultConfig()
	config.Address = c.consulEndpoint
	client, err := consul.NewClient(config)
	if err != nil {
		return nil, err
	}
	return client, nil
}

func (c *ConsulProvider) Stop() {
	c.client.Agent().ServiceDeregister(c.serviceId)
	c.getServiceLoop.Stop()
	c.ttlServiceLoop.Stop()
}
