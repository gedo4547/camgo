package runtime

import (
	"github.com/gedo4547/camgo/addresses"
	"github.com/gedo4547/camgo/cmpnts"
)

type RuntimeProduce struct {
	ft *cmpnts.Feature
}

func (r *RuntimeProduce) Awake(ft *cmpnts.Feature) {
	r.ft = ft
}

func (r *RuntimeProduce) AddActor(name string, fn func(silo *cmpnts.Silo)) (addresses.PID, error) {
	ar, _ := r.ft.GetCarrierT[*ActorRuntime]()
	spawn := ar.GetSystem().GetUserSpawn()
	a, e := spawn.AddActor(name, fn)
	if e != nil {
		var z addresses.PID
		return z, e
	}
	return a.GetPID(), nil
}

func (r *RuntimeProduce) GetActor(name string) (addresses.PID, error) {
	ar, _ := r.ft.GetCarrierT[*ActorRuntime]()
	spawn := ar.GetSystem().GetUserSpawn()
	a, e := spawn.GetActor(name)
	if e != nil {
		var z addresses.PID
		return z, e
	}
	return a.GetPID(), nil
}

func (r *RuntimeProduce) RemoveActor(name string) (bool, error) {
	ar, _ := r.ft.GetCarrierT[*ActorRuntime]()
	spawn := ar.GetSystem().GetUserSpawn()
	b, e := spawn.RemoveActor(name)
	if e != nil {
		return false, e
	}
	return b, nil
}
