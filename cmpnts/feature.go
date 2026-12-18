package cmpnts

import "github.com/gedo4547/camgo/classprns"

type Feature struct {
	silo *Silo
}

func newFeature(silo *Silo) *Feature {
	return &Feature{
		silo: silo,
	}
}

func (f *Feature) GetCarrier() any {
	return f.silo.GetCarrier()
}

func (f *Feature) GetCarrierT[TCarrier any]() (TCarrier, bool) {
	return f.silo.GetCarrierT[TCarrier]()
}

func (f *Feature) AddComponentT[TComponent Component](fn func() TComponent) (TComponent, error) {
	return f.silo.AddComponentT(fn)
}

func (f *Feature) AddComponentTA[TComponent Component](args any, fn func() TComponent) (TComponent, error) {
	return f.silo.AddComponentTA(args, fn)
}

func (f *Feature) AddComponentM(mark string, fn func() Component) (Component, error) {
	return f.silo.AddComponentM(mark, fn)
}

func (f *Feature) AddComponentMA(mark string, args any, fn func() Component) (Component, error) {
	return f.silo.AddComponentMA(mark, args, fn)
}

func (f *Feature) GetComponentT[TComponent Component]() (TComponent, error) {
	return f.silo.GetComponentT[TComponent]()
}

func (f *Feature) GetComponentM(mark string) Component {
	return f.silo.GetComponentM(mark)
}

func (f *Feature) GetComponentPrnT[TComponent Component]() *classprns.Classprn[TComponent] {
	return f.silo.GetComponentPrnT[TComponent]()
}

func (f *Feature) GetComponentPrnM(mark string) *classprns.Classprn[Component] {
	return f.silo.GetComponentPrnM(mark)
}

func (f *Feature) DelComponentT[TComponent Component]() (bool, error) {
	return f.silo.DelComponentT[TComponent]()
}

func (f *Feature) DelComponentTA[TComponent Component](args any) (bool, error) {
	return f.silo.DelComponentTA[TComponent](args)
}

func (f *Feature) DelComponentM(mark string) (bool, error) {
	return f.silo.DelComponentM(mark)
}

func (f *Feature) DelComponentMA(mark string, args any) (bool, error) {
	return f.silo.DelComponentMA(mark, args)
}

func (f *Feature) DelComponentMARC(mark string, args any) (Component, error) {
	return f.silo.DelComponentMARC(mark, args)
}

func (f *Feature) SelectComponentRC(fn func(mark string, c Component) bool) ([]Component, error) {
	return f.silo.SelectComponentRC(fn)
}

func (f *Feature) SelectComponentRM(fn func(mark string, c Component) bool) ([]string, error) {
	return f.silo.SelectComponentRM(fn)
}
