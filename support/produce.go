package support

import (
	"errors"

	"github.com/gedo4547/camgo/actors"
	"github.com/gedo4547/camgo/addresses"
	"github.com/gedo4547/camgo/cmpnts"
)

type Produce struct {
	ft *cmpnts.Feature
}

func (p *Produce) Awake(ft *cmpnts.Feature) {
	p.ft = ft
}

func (p *Produce) Start(args any) {

}

func (p *Produce) AddActor(name string, fn func(silo *cmpnts.Silo)) (addresses.PID, error) {
	currentActor, ok := p.ft.GetCarrierT[*actors.Actoress]()
	if !ok {
		var z addresses.PID
		return z, errors.New("The carrier is not the actor.")
	}

	actor, err := currentActor.GetSystem().GetUserSpawn().AddActor(name, fn)
	if err != nil {
		var z addresses.PID
		return z, err
	}

	return actor.GetPID(), nil
}

func (p *Produce) GetActor(name string) (addresses.PID, error) {
	currentActor, ok := p.ft.GetCarrierT[*actors.Actoress]()
	if !ok {
		var z addresses.PID
		return z, errors.New("The carrier is not the actor.")
	}
	actor, err := currentActor.GetSystem().GetUserSpawn().GetActor(name)
	if err != nil {
		var z addresses.PID
		return z, err
	}

	return actor.GetPID(), nil
}

func (p *Produce) RemoveActor(name string) (bool, error) {
	currentActor, ok := p.ft.GetCarrierT[*actors.Actoress]()
	if !ok {
		return false, errors.New("The carrier is not the actor.")
	}
	return currentActor.GetSystem().GetUserSpawn().RemoveActor(name)
}

func (p *Produce) Stop(args any) {
}
