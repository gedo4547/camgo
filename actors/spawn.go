package actors

import (
	"errors"
	"iter"

	"github.com/gedo4547/camgo/addresses"
	"github.com/gedo4547/camgo/cmpnts"
	"github.com/gedo4547/camgo/collections"
	"github.com/gedo4547/camgo/utility"
)

const (
	max_size = 1024
)

func newSpawn(addr addresses.Address, kind uint8, sp func() *ActorSystem, ac func(silo *cmpnts.Silo)) *ActorSpawn {
	return &ActorSpawn{
		addr: addr,
		kind: kind,
		dic:  collections.NewConcurrentDictionary[string, *Actoress](),
		sp:   sp,
		ac:   ac,
	}
}

type ActorSpawn struct {
	addr addresses.Address
	kind uint8
	dic  *collections.ConcurrentDictionary[string, *Actoress]
	sp   func() *ActorSystem
	ac   func(silo *cmpnts.Silo)
}

func (s *ActorSpawn) IsEmpty() bool {
	return s.dic.IsEmpty()
}

func (s *ActorSpawn) GetAddress() addresses.Address {
	return s.addr
}

func (s *ActorSpawn) GetKind() uint8 {
	return s.kind
}

func (s *ActorSpawn) GetNames() iter.Seq[string] {
	return s.dic.Keys()
}

func (s *ActorSpawn) AddActor(name string, fn func(silo *cmpnts.Silo)) (*Actoress, error) {
	if utility.IsNull(name) {
		return nil, errors.New("actor name is null")
	}

	pid := addresses.NewPID(s.addr, s.kind, name)
	actor := newActoress(pid, max_size, s.sp)
	if s.dic.TryAdd(name, actor) {
		actor.Write(&startEvent{fn: func(silo *cmpnts.Silo) {
			s.ac(silo)
			fn(silo)
		}})
		return actor, nil
	}
	return nil, errors.New("addition actor failed")
}

func (s *ActorSpawn) GetActor(name string) (*Actoress, error) {
	if utility.IsNull(name) {
		return nil, errors.New("actor name is null")
	}
	if val, ok := s.dic.TryGetValue(name); ok {
		return val, nil
	}
	return nil, errors.New("actor not found")
}

func (s *ActorSpawn) RemoveActor(name string) (bool, error) {
	if utility.IsNull(name) {
		return false, errors.New("actor name is null")
	}

	if val, ok := s.dic.TryRemove(name); ok {
		val.Write(stop)
		return true, nil
	}
	return false, nil
}

func (s *ActorSpawn) Clear() {
	keys := collections.NewList[string]()
	for k := range s.dic.All() {
		keys.Add(k)
	}
	for _, key := range keys.All() {
		_, _ = s.RemoveActor(key)
	}
	s.dic.Clear()
}
