package support

import (
	"github.com/gedo4547/camgo/actors"
	"github.com/gedo4547/camgo/addresses"
	"github.com/gedo4547/camgo/cmpnts"
	"github.com/gedo4547/camgo/collections"
	"github.com/gedo4547/camgo/defaults"
	"github.com/gedo4547/camgo/metrics"
)

func NewFleet() *Fleet {
	return &Fleet{}
}

type SelectClusterDelegate = func(token int32, dict collections.ReadonlyDict[addresses.Address, metrics.ClusterSnapshoot]) (addresses.Address, bool)

type Fleet struct {
	actor *actors.Actoress
	url   string
}

func (f *Fleet) Awake(ft *cmpnts.Feature) {
	f.actor, _ = ft.GetCarrierT[*actors.Actoress]()
}

// Start implements [cmpnts.Startable].
func (f *Fleet) Start(args any) {
}

func (f *Fleet) GetCurrentClusterEnvState() (metrics.ClusterSnapshoot, bool) {
	return f.GetClusterEnvState(f.actor.GetAddress())
}

func (f *Fleet) GetClusterEnvState(addr addresses.Address) (metrics.ClusterSnapshoot, bool) {
	dict, err := f.getAllClusterEnv()
	if err != nil {
		var zero metrics.ClusterSnapshoot
		return zero, false
	}
	val, ok := dict.TryGetValue(addr)
	if !ok {
		var zero metrics.ClusterSnapshoot
		return zero, false
	}
	return val, true
}

func (f *Fleet) SelectCluster(token int32, fn SelectClusterDelegate) (addresses.Address, bool) {
	dict, err := f.getAllClusterEnv()
	if err != nil {
		var zero addresses.Address
		return zero, false
	}
	return fn(token, dict)
}

func (f *Fleet) getAllClusterEnv() (collections.ReadonlyDict[addresses.Address, metrics.ClusterSnapshoot], error) {
	collector, err := f.actor.GetSystem().GetDepend().Get[*metrics.MetricsCollector](defaults.MetricsDepend)
	if err != nil {
		return nil, err
	}
	return collector.GetClusterSnapshoots(), nil
}

// Stop implements [cmpnts.Stoppable].
func (f *Fleet) Stop(args any) {

}
