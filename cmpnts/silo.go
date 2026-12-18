package cmpnts

import (
	"fmt"
	"iter"
	"reflect"

	"github.com/gedo4547/camgo/classprns"
	"github.com/gedo4547/camgo/collections"
)

func NewSilo(carrierCite func() any) *Silo {
	return &Silo{
		dic:         collections.NewDictionary[string, Component](),
		carrierCite: carrierCite,
	}
}

func NewConcurrentSilo(carrierCite func() any) *Silo {
	return &Silo{
		dic:         collections.NewConcurrentDictionary[string, Component](),
		carrierCite: carrierCite,
	}
}

type Silo struct {
	dic         collections.Dict[string, Component]
	carrierCite func() any
}

func (s *Silo) GetCarrier() any {
	return s.carrierCite()
}

func (s *Silo) GetCarrierT[TCarrier any]() (TCarrier, bool) {
	v, ok := s.carrierCite().(TCarrier)
	if ok {
		return v, true
	}
	var z TCarrier
	return z, false
}

func (s *Silo) GetMarks() iter.Seq[string] {
	return s.dic.Keys()
}

func (s *Silo) AddComponentT[TComponent Component](fn func() TComponent) (TComponent, error) {
	return s.AddComponentTA(nil, fn)
}

func (s *Silo) AddComponentTA[TComponent Component](args any, fn func() TComponent) (TComponent, error) {
	typ := reflect.TypeFor[TComponent]()
	c, e := s.AddComponentMA(typ.String(), args, func() Component {
		return fn()
	})
	return c.(TComponent), e
}

func (s *Silo) AddComponentM(mark string, fn func() Component) (Component, error) {
	return s.AddComponentMA(mark, nil, fn)
}

func (s *Silo) AddComponentMA(mark string, args any, fn func() Component) (Component, error) {
	c := fn()
	var cmpnt Component = c
	if cmpnt == nil {
		var zero Component
		return zero, fmt.Errorf("component is null")
	}

	if !s.dic.TryAdd(mark, cmpnt) {
		var zero Component
		return zero, fmt.Errorf("component of mark %s already exists", mark)
	}

	cmpnt.Awake(newFeature(s))
	if v, ok := cmpnt.(Startable); ok {
		v.Start(args)
	}
	return c, nil
}

func (s *Silo) GetComponentPrnT[TComponent Component]() *classprns.Classprn[TComponent] {
	c, _ := classprns.NewClassprnE(func() (TComponent, error) {
		return s.GetComponentT[TComponent]()
	})
	return c
}

func (s *Silo) GetComponentPrnM(mark string) *classprns.Classprn[Component] {
	c, _ := classprns.NewClassprnE(func() (Component, error) {
		c := s.GetComponentM(mark)
		return c, nil
	})
	return c
}

func (s *Silo) GetComponentT[TComponent Component]() (TComponent, error) {
	typ := reflect.TypeFor[TComponent]()
	c := s.GetComponentM(typ.String())

	cmpnt, ok := c.(TComponent)
	if !ok {
		var zero TComponent
		return zero, fmt.Errorf("type assertion failed for %s", typ.String())
	}
	return cmpnt, nil
}

func (s *Silo) GetComponentM(mark string) Component {
	c, ok := s.dic.TryGetValue(mark)
	if !ok {
		var zero Component
		return zero
	}
	return c
}

func (s *Silo) DelComponentT[TComponent Component]() (bool, error) {
	return s.DelComponentTA[TComponent](nil)
}

func (s *Silo) DelComponentTA[TComponent Component](args any) (bool, error) {
	typ := reflect.TypeFor[TComponent]()
	return s.DelComponentMA(typ.String(), args)
}

func (s *Silo) DelComponentM(mark string) (bool, error) {
	return s.DelComponentMA(mark, nil)
}

func (s *Silo) DelComponentMA(mark string, args any) (bool, error) {
	c, e := s.DelComponentMARC(mark, args)
	if e != nil {
		return false, e
	}

	if c == nil {
		return false, nil
	}

	return true, nil
}

func (s *Silo) DelComponentMARC(mark string, args any) (Component, error) {
	cmpnt, ok := s.dic.TryRemove(mark)
	if !ok {
		return nil, fmt.Errorf("component of mark %s not found", mark)
	}
	if v, ok := cmpnt.(Stoppable); ok {
		v.Stop(args)
	}
	return cmpnt, nil
}

func (s *Silo) SelectComponentRC(fn func(mark string, c Component) bool) ([]Component, error) {
	if fn == nil {
		return nil, fmt.Errorf("fn is null")
	}
	arr := []Component{}
	for k, v := range s.dic.All() {
		if b := fn(k, v); b {
			arr = append(arr, v)
		}
	}
	return arr, nil
}

func (s *Silo) SelectComponentRM(fn func(mark string, c Component) bool) ([]string, error) {
	if fn == nil {
		return nil, fmt.Errorf("fn is null")
	}
	arr := []string{}
	for k, v := range s.dic.All() {
		if b := fn(k, v); b {
			arr = append(arr, k)
		}
	}
	return arr, nil
}

func (s *Silo) Clear() {

	arr := []string{}
	for key := range s.dic.All() {
		arr = append(arr, key)
	}

	for _, v := range arr {
		s.DelComponentMA(v, nil)
	}

	s.dic.Clear()
}
