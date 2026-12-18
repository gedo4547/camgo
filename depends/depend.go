package depends

import (
	"errors"

	"github.com/gedo4547/camgo/cmpnts"
)

func NewDepend() *Depend {
	d := &Depend{}
	fn := func() any {
		return d
	}
	d.silo = cmpnts.NewConcurrentSilo(fn)
	return d
}

type Dependency[T any] struct {
	value T
}

func (d *Dependency[T]) Awake(ft *cmpnts.Feature) {
}

func (d *Dependency[T]) GetValue() T {
	return d.value
}

type Depend struct {
	silo *cmpnts.Silo
}

func (d *Depend) Add[T any](mark string, item T) error {
	_, e := d.silo.AddComponentM(mark, func() cmpnts.Component {
		return &Dependency[T]{
			value: item,
		}
	})

	return e
}

func (d *Depend) Get[T any](mark string) (T, error) {
	c := d.silo.GetComponentM(mark)
	if c == nil {
		var zero T
		return zero, errors.New("The item was not found.")
	}

	e, ok := c.(*Dependency[T])
	if !ok {
		var zero T
		return zero, errors.New("Not of the specified type.")
	}

	return e.GetValue(), nil
}
