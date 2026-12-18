package cluster

import (
	"iter"

	"github.com/gedo4547/camgo/actors"
	"github.com/gedo4547/camgo/addresses"
	"github.com/gedo4547/camgo/cmpnts"
	"github.com/gedo4547/camgo/collections"
	"github.com/gedo4547/camgo/remote"
)

type ClusterMasterer interface {
	GetCurrentAddress() addresses.Address
	GetConnectedAddress() iter.Seq[addresses.Address]
	AddMember(addr addresses.Address, uri string) (bool, error)
	DelMember(addr addresses.Address) (bool, error)
	ContainsMember(addr addresses.Address) bool
	IsAddingMember(addr addresses.Address) bool
	IsAddedMember(addr addresses.Address) bool
}

func NewClusterMaster(system *actors.ActorSystem) *ClusterMaster {
	return &ClusterMaster{
		system: system,
	}
}

type ClusterMaster struct {
	ft     *cmpnts.Feature
	system *actors.ActorSystem
	adding *collections.ConcurrentHashset[addresses.Address]
}

func (cm *ClusterMaster) Awake(ft *cmpnts.Feature) {
	cm.ft = ft
	cm.adding = collections.NewConcurrentHashset[addresses.Address]()
}

func (cm *ClusterMaster) GetCurrentAddress() addresses.Address {
	return cm.system.GetAddress()
}

func (cm *ClusterMaster) GetConnectedAddress() iter.Seq[addresses.Address] {
	return cm.system.GetRemoteBreed().GetAddresss()
}

func (cm *ClusterMaster) AddMember(addr addresses.Address, uri string) (bool, error) {
	if cm.IsAddedMember(addr) {
		return false, nil
	}
	if cm.IsAddingMember(addr) {
		return false, nil
	}
	cm.adding.TryAdd(addr)

	client := remote.NewGrpcClient()
	err := client.Start(uri)
	if err != nil {
		cm.adding.TryRemove(addr)
		return false, err
	}
	cm.addCluster(addr, client)
	return true, nil
}

func (cm *ClusterMaster) DelMember(addr addresses.Address) (bool, error) {
	return cm.delCluster(addr)
}

func (cm *ClusterMaster) addCluster(addr addresses.Address, client *remote.GrpcClient) {
	cm.system.GetRemoteBreed().AddActor(addr, func(silo *cmpnts.Silo) {
		silo.AddComponentT(func() *remote.Remoteor {
			return remote.NewRemoteor(addr, client, func(a addresses.Address) { cm.delCluster(addr) })
		})
	})
	cm.adding.TryRemove(addr)
	det, err := cm.ft.GetComponentT[*ClusterDetector]()
	if err != nil {
		return
	}
	if det != nil {
		det.notifyClusterActive(addr)
	}
}

func (cm *ClusterMaster) delCluster(addr addresses.Address) (bool, error) {
	_, err := cm.system.GetRemoteBreed().RemoveActor(addr)
	if err != nil {
		return false, err
	}
	det, err := cm.ft.GetComponentT[*ClusterDetector]()
	if err != nil {
		return false, err
	}
	if det != nil {
		det.notifyClusterInactive(addr)
	}
	return true, nil
}

func (cm *ClusterMaster) ContainsMember(addr addresses.Address) bool {
	return cm.IsAddingMember(addr) || cm.IsAddedMember(addr)
}

func (cm *ClusterMaster) IsAddingMember(addr addresses.Address) bool {
	return cm.adding.Contains(addr)
}

func (cm *ClusterMaster) IsAddedMember(addr addresses.Address) bool {
	v, _ := cm.system.GetRemoteBreed().GetActor(addr)
	return v != nil
}
