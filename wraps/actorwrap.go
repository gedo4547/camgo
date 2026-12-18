package wraps

import (
	"github.com/gedo4547/camgo/actors"
	"github.com/gedo4547/camgo/addresses"
	"github.com/gedo4547/camgo/cmpnts"
	"github.com/gedo4547/camgo/depends"
	"github.com/gedo4547/camgo/support"

	"errors"

	"github.com/rs/zerolog"
)

func NewActorwrapFT(ft *cmpnts.Feature) (*Actorwrap, error) {

	if act, ok := ft.GetCarrierT[*actors.Actoress](); ok {
		return NewActorwrap(act)
	}

	return nil, errors.New("carrier not actor")
}

func NewActorwrap(actor *actors.Actoress) (*Actorwrap, error) {
	if actor == nil {
		return nil, errors.New("actor is null")
	}

	aw := &Actorwrap{
		actor: actor,
	}

	aw.times, _ = actor.GetSilo().GetComponentT[*support.Times]()
	aw.input, _ = actor.GetSilo().GetComponentT[*support.Input]()
	aw.output, _ = actor.GetSilo().GetComponentT[*support.Output]()
	aw.produce, _ = actor.GetSilo().GetComponentT[*support.Produce]()
	aw.asyncs, _ = actor.GetSilo().GetComponentT[*support.Asyncs]()
	aw.tasks, _ = actor.GetSilo().GetComponentT[*support.Tasks]()
	aw.fleet, _ = actor.GetSilo().GetCarrierT[*support.Fleet]()

	return aw, nil
}

type Actorwrap struct {
	actor   *actors.Actoress
	times   *support.Times
	input   *support.Input
	output  *support.Output
	produce *support.Produce
	asyncs  *support.Asyncs
	tasks   *support.Tasks
	fleet   *support.Fleet
}

func (a *Actorwrap) GetActoress() *actors.Actoress {
	return a.actor
}

func (a *Actorwrap) GetPID() addresses.PID {
	return a.actor.GetPID()
}

func (a *Actorwrap) GetSilo() *cmpnts.Silo {
	return a.actor.GetSilo()
}

func (a *Actorwrap) GetSystem() *actors.ActorSystem {
	return a.actor.GetSystem()
}

func (a *Actorwrap) GetDepend() *depends.Depend {
	return a.GetSystem().GetDepend()
}

func (a *Actorwrap) GetCahce() *depends.Cached {
	return a.GetSystem().GetCached()
}

func (a *Actorwrap) CreateLogger() *zerolog.Logger {
	return a.GetSystem().CreateLogger()
}

func (a *Actorwrap) GetTimes() *support.Times {
	return a.times
}

func (a *Actorwrap) GetInput() *support.Input {
	return a.input
}

func (a *Actorwrap) GetOutput() *support.Output {
	return a.output
}

func (a *Actorwrap) GetProduce() *support.Produce {
	return a.produce
}

func (a *Actorwrap) GetAsyncs() *support.Asyncs {
	return a.asyncs
}

func (a *Actorwrap) GetTasks() *support.Tasks {
	return a.tasks
}

func (a *Actorwrap) GetFleet() *support.Fleet {
	return a.fleet
}
