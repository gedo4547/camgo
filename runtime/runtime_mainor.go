package runtime

import (
	"github.com/gedo4547/camgo/actors"
	"github.com/gedo4547/camgo/cmpnts"
	"github.com/gedo4547/camgo/wraps"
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
