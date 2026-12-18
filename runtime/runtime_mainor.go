package runtime

import (
	"camgo/actors"
	"camgo/cmpnts"
	"camgo/wraps"
)

type RuntimeMainor struct {
	actorwrap *wraps.Actorwrap
}

func (m *RuntimeMainor) Awake(ft *cmpnts.Feature) {
	actor, _ := ft.GetCarrierT[*actors.Actoress]()
	m.actorwrap, _ = wraps.NewActorwrap(actor)
}

func (m *RuntimeMainor) Start(args any) {
}

func (m *RuntimeMainor) GetActorwrap() *wraps.Actorwrap {
	if m.actorwrap == nil {
		return nil
	}
	return m.actorwrap
}

func (m *RuntimeMainor) Stop(args any) {
}
