package metrics

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gedo4547/camgo/actors"
	"github.com/gedo4547/camgo/addresses"
	"github.com/gedo4547/camgo/collections"
	"github.com/gedo4547/camgo/loops"
	"github.com/gedo4547/camgo/remote"
	"github.com/gedo4547/camgo/utility"

	"github.com/rs/zerolog"
)

func NewMetricsCollector(opt MetricsOptions) *MetricsCollector {
	var reportUrl string
	var queryUrl string
	if opt.Huburl == "" {
		reportUrl = ""
		queryUrl = ""
	} else {
		reportUrl = "http://" + opt.Huburl + "/api/clusters/report"
		queryUrl = "http://" + opt.Huburl + "/api/clusters/services/query"
	}
	timeloop := loops.NewTimeLoopDur(time.Duration(opt.PefreshPeriodms) * time.Millisecond)
	return &MetricsCollector{
		reportUrl:           reportUrl,
		queryUrl:            queryUrl,
		bindEndpoint:        opt.BindEndpoint,
		system:              opt.System,
		envCollector:        opt.EnvCollector,
		logger:              opt.Logger,
		timeloop:            timeloop,
		clusterSnapshootMap: collections.NewConcurrentDictionary[addresses.Address, ClusterSnapshoot](),
	}
}

type MetricsCollector struct {
	reportUrl               string
	queryUrl                string
	bindEndpoint            string
	system                  *actors.ActorSystem
	envCollector            EnvironmentCollector
	timeloop                *loops.TimeLoop
	logger                  *zerolog.Logger
	currentClusterSnapshoot ClusterSnapshoot
	clusterSnapshootMap     *collections.ConcurrentDictionary[addresses.Address, ClusterSnapshoot]
}

func (m *MetricsCollector) Start() {
	m.repost()
	m.timeloop.AddListener(func() {
		m.repost()
		m.query()
	})
}

func (m *MetricsCollector) GetClusterSnapshoots() collections.ReadonlyDict[addresses.Address, ClusterSnapshoot] {
	return m.clusterSnapshootMap
}

func (m *MetricsCollector) query() {
	m.clusterSnapshootMap.Clear()
	m.clusterSnapshootMap.TryAdd(m.system.GetAddress(), m.currentClusterSnapshoot)

	if m.queryUrl == "" {
		return
	}

	if m.system.GetRemoteBreed().IsEmpty() {
		return
	}

	addrs := m.system.GetRemoteBreed().GetAddresss()
	list := collections.NewList[clusterService]()
	for addr := range addrs {
		list.Add(clusterService{
			ClusterId: addr.GetClusterId(),
			ServiceId: addr.GetServiceId(),
		})
	}
	data, err := json.Marshal(clusterQueryReq{
		Services: list.ToArray(),
	})
	if err != nil {
		if m.logger.Error().Enabled() {
			m.logger.Error().Err(err)
		}
		return
	}
	resp, err := utility.HttpSendWithPost(m.queryUrl, data, 10)
	if err != nil {
		if m.logger.Error().Enabled() {
			m.logger.Error().Err(err)
		}
		return
	}
	if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusCreated {
		var resList []clusterQueryRes
		err := json.Unmarshal(resp.Body, &resList)
		if err != nil {
			if m.logger.Error().Enabled() {
				m.logger.Error().Err(err)
			}
			return
		}
		for _, res := range resList {
			addr := addresses.NewAddress(res.ClusterId, res.ServiceId)
			m.clusterSnapshootMap.TryAdd(addr, ClusterSnapshoot{
				Addr:   addr,
				Cpu:    res.Cpu,
				Memory: res.Memory,
				Gpus:   res.Gpu,
			})
		}
		if m.logger.Debug().Enabled() {
			m.logger.Debug().Msg("metrics query succeed")
		}
	} else {
		if m.logger.Error().Enabled() {
			m.logger.Error().Int("StatusCode", resp.StatusCode).Str("text", string(resp.Body)).Msg("metrics query fail")
		}
	}

}

func (m *MetricsCollector) repost() {
	env := m.collect()
	m.currentClusterSnapshoot = ClusterSnapshoot{
		Addr:   addresses.NewAddress(env.ClusterId, env.ServiceId),
		Cpu:    env.Cpu,
		Memory: env.Memory,
		Gpus:   env.Gpu,
	}

	if m.reportUrl == "" {
		return
	}

	data, err := json.Marshal(env)
	if err != nil {
		if m.logger.Error().Enabled() {
			m.logger.Error().Msg(err.Error())
		}
	}
	resp, err := utility.HttpSendWithPost(m.reportUrl, data, 10)
	if err != nil {
		if m.logger.Error().Enabled() {
			m.logger.Error().Err(err).Msg("http client send fail")
		}
	} else {
		if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusCreated {
			if m.logger.Debug().Enabled() {
				m.logger.Debug().Str("text", string(resp.Body)).Msg("metrics repost succeed")
			}
		} else {
			if m.logger.Error().Enabled() {
				m.logger.Error().Int("StatusCode", resp.StatusCode).Str("text", string(resp.Body)).Msg("metrics repost fail")
			}
		}
	}
}

func (m *MetricsCollector) collect() envinfo {
	env := envinfo{}
	env.ClusterId = m.system.GetAddress().GetClusterId()
	env.ServiceId = m.system.GetAddress().GetServiceId()
	env.Host = m.bindEndpoint
	cpuinfo := m.envCollector.GetCpuCorrelativeInfo()
	env.Cpu = CpuState{
		UsagePercent: cpuinfo.Percentage,
	}
	env.Memory = MemoryState{
		Used:  cpuinfo.UsedMemoryBytes,
		Total: cpuinfo.TotalMemoryBytes,
	}

	gpuinfo := m.envCollector.GetGpuCorrelativeInfo()
	env.Gpu = []GpuState{}
	for i := 0; i < len(gpuinfo); i++ {
		gpu := gpuinfo[i]
		env.Gpu = append(env.Gpu, GpuState{
			Index:        gpu.Index,
			Name:         gpu.Name,
			UsagePercent: gpu.Percentage,
			MemoryUsed:   gpu.UsedVideoMemoryBytes,
			MemoryTotal:  gpu.TotalVideoMemoryBytes,
		})
	}

	addresss := m.system.GetRemoteBreed().GetAddresss()
	for addr := range addresss {
		act, err := m.system.GetRemoteBreed().GetActor(addr)
		if err != nil {
			continue
		}
		rem, err := act.GetSilo().GetComponentT[*remote.Remoteor]()
		if err != nil {
			continue
		}

		env.ConnectedServices = append(env.ConnectedServices, connectedService{
			ServiceName: addr.String(),
			Host:        rem.GetConnectedEndpoint(),
		})
	}

	systnames := m.system.GetSystSpawn().GetNames()
	for name := range systnames {
		act, err := m.system.GetSystSpawn().GetActor(name)
		if err != nil {
			continue
		}

		components := collections.NewList[string]()
		for componentName := range act.GetSilo().GetMarks() {
			components.Add(componentName)
		}
		env.Actors = append(env.Actors, actorState{
			Name:            name,
			Typed:           int32(m.system.GetSystSpawn().GetKind()),
			BacklogMessages: uint64(act.GetCount()),
			Components:      components.ToArray(),
		})
	}

	usernames := m.system.GetUserSpawn().GetNames()
	for name := range usernames {
		act, err := m.system.GetUserSpawn().GetActor(name)
		if err != nil {
			continue
		}
		components := collections.NewList[string]()
		for componentName := range act.GetSilo().GetMarks() {
			components.Add(componentName)
		}
		env.Actors = append(env.Actors, actorState{
			Name:            name,
			Typed:           int32(m.system.GetUserSpawn().GetKind()),
			BacklogMessages: uint64(act.GetCount()),
			Components:      components.ToArray(),
		})
	}
	return env
}

func (m *MetricsCollector) Stop(args any) {

}

type ClusterSnapshoot struct {
	Addr   addresses.Address
	Cpu    CpuState
	Memory MemoryState
	Gpus   []GpuState
}

type clusterQueryReq struct {
	Services []clusterService `json:"services"`
}

type clusterService struct {
	ClusterId string `json:"clusterId"`
	ServiceId string `json:"serviceId"`
}

type clusterQueryRes struct {
	ClusterId string      `json:"clusterId"`
	ServiceId string      `json:"serviceId"`
	Cpu       CpuState    `json:"cpu"`
	Memory    MemoryState `json:"memory"`
	Gpu       []GpuState  `json:"gpu"`
}

type envinfo struct {
	ClusterId         string             `json:"clusterId"`
	ServiceId         string             `json:"serviceId"`
	Host              string             `json:"host"`
	ConnectedServices []connectedService `json:"connectedServices"`
	Cpu               CpuState           `json:"cpu"`
	Memory            MemoryState        `json:"memory"`
	Gpu               []GpuState         `json:"gpu"`
	Actors            []actorState       `json:"actors"`
}

type connectedService struct {
	ServiceName string `json:"serviceName"`
	Host        string `json:"host"`
}

type CpuState struct {
	UsagePercent float64 `json:"usagePercent"`
}

type MemoryState struct {
	Total uint64 `json:"total"`
	Used  uint64 `json:"used"`
}

type GpuState struct {
	Index        int32   `json:"index"`
	Name         string  `json:"name"`
	UsagePercent float64 `json:"usagePercent"`
	MemoryTotal  uint64  `json:"memoryTotal"`
	MemoryUsed   uint64  `json:"memoryUsed"`
}

type actorState struct {
	Name            string   `json:"name"`
	Typed           int32    `json:"typed"`
	BacklogMessages uint64   `json:"backlogMessages"`
	Components      []string `json:"components"`
}
