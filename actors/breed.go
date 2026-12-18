package actors

import (
	"errors"
	"iter"

	"github.com/gedo4547/camgo/addresses"
	"github.com/gedo4547/camgo/cmpnts"
	"github.com/gedo4547/camgo/collections"
)

func newBreed(sp func() *ActorSystem) *RemoteBreed {
	return &RemoteBreed{
		dic: collections.NewConcurrentDictionary[addresses.Address, *Actoress](),
		sp:  sp,
	}
}

type RemoteBreed struct {
	dic *collections.ConcurrentDictionary[addresses.Address, *Actoress]
	sp  func() *ActorSystem
}

func (s *RemoteBreed) IsEmpty() bool {
	return s.dic.IsEmpty()
}

func (s *RemoteBreed) GetAddresss() iter.Seq[addresses.Address] {
	return s.dic.Keys()
}

func (s *RemoteBreed) AddActor(addr addresses.Address, fn func(silo *cmpnts.Silo)) (*Actoress, error) {
	if addr == addresses.EmptyAddress || addr == addresses.LocalAddress {
		return nil, errors.New("Incorrect cluster")
	}

	actor := newActoress1(addr, max_size, s.sp)
	if s.dic.TryAdd(addr, actor) {
		actor.Write(&startEvent{fn: func(silo *cmpnts.Silo) {
			fn(silo)
		}})
		return actor, nil
	}
	return nil, errors.New("addition actor failed")
}

func (s *RemoteBreed) GetActor(addr addresses.Address) (*Actoress, error) {
	if addr == addresses.EmptyAddress || addr == addresses.LocalAddress {
		return nil, errors.New("Incorrect cluster")
	}
	if val, ok := s.dic.TryGetValue(addr); ok {
		return val, nil
	}
	return nil, nil
}

func (s *RemoteBreed) RemoveActor(addr addresses.Address) (bool, error) {
	if addr == addresses.EmptyAddress || addr == addresses.LocalAddress {
		return false, errors.New("Incorrect cluster")
	}

	if val, ok := s.dic.TryRemove(addr); ok {
		val.Write(stop)
		return true, nil
	}
	return false, nil
}

func (s *RemoteBreed) Clear() {
	keys := collections.NewList[addresses.Address]()
	for k := range s.dic.All() {
		keys.Add(k)
	}
	for _, key := range keys.All() {
		_, _ = s.RemoveActor(key)
	}
	s.dic.Clear()
}
