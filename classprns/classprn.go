package classprns

import (
	"errors"

	"github.com/gedo4547/camgo/commons"
)

func NewClassprn[T any](fn func() (T, error)) *Classprn[T] {
	if fn == nil {
		println("fn is nil")
	}
	return &Classprn[T]{fn: fn}
}

func NewClassprnE[T any](fn func() (T, error)) (*Classprn[T], error) {
	if fn == nil {
		return nil, errors.New("fn is nil")
	}
	return &Classprn[T]{fn: fn}, nil
}

type Classprn[T any] struct {
	inited bool
	fn     func() (T, error)
	cache  T
}

func (c *Classprn[T]) GetResult() commons.OpResult[T] {
	if !c.inited {
		item, e := c.fn()
		if e != nil {
			return commons.NewResultErr[T](e)
		}
		c.inited = true
		c.cache = item
	}

	return commons.NewResultVal[T](c.cache)
}
