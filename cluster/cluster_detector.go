package cluster

import (
	"errors"

	"github.com/gedo4547/camgo/addresses"
	"github.com/gedo4547/camgo/cmpnts"
	"github.com/gedo4547/camgo/collections"
)

type ClusterState int

func (cs ClusterState) IsActive() bool {
	return cs == clusterActive
}

func (cs ClusterState) IsInactive() bool {
	return cs == clusterInactive
}

const (
	clusterActive   ClusterState = 1
	clusterInactive ClusterState = 2
)

type ClusterDetector struct {
	cdic *collections.ConcurrentDictionary[string, func(addr addresses.Address, state ClusterState)]
	adic *collections.ConcurrentDictionary[addresses.Address, func(addr addresses.Address, state ClusterState)]
}

func (rd *ClusterDetector) Awake(ft *cmpnts.Feature) {
	rd.cdic = collections.NewConcurrentDictionary[string, func(addr addresses.Address, state ClusterState)]()
	rd.adic = collections.NewConcurrentDictionary[addresses.Address, func(addr addresses.Address, state ClusterState)]()
}

func (rd *ClusterDetector) AddClusterListenerC(clusterId string, fn func(addr addresses.Address, state ClusterState)) (bool, error) {
	if fn == nil {
		return false, errors.New("fn is null")
	}

	b := rd.cdic.TryAdd(clusterId, fn)
	return b, nil
}
func (rd *ClusterDetector) AddClusterListenerA(addr addresses.Address, fn func(addr addresses.Address, state ClusterState)) (bool, error) {
	if fn == nil {
		return false, errors.New("fn is null")
	}
	b := rd.adic.TryAdd(addr, fn)
	return b, nil
}

func (rd *ClusterDetector) notifyClusterActive(addr addresses.Address) {
	if val, ok := rd.cdic.TryGetValue(addr.GetClusterId()); ok {
		val(addr, clusterActive)
	}
	if val, ok := rd.adic.TryGetValue(addr); ok {
		val(addr, clusterActive)
	}
}

func (rd *ClusterDetector) notifyClusterInactive(addr addresses.Address) {
	if val, ok := rd.cdic.TryGetValue(addr.GetClusterId()); ok {
		val(addr, clusterInactive)
	}
	if val, ok := rd.adic.TryGetValue(addr); ok {
		val(addr, clusterInactive)
	}
}
