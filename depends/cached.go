package depends

import (
	"errors"
	"time"

	"github.com/gedo4547/camgo/cmpnts"
	"github.com/gedo4547/camgo/worlds"
)

func NewCached() *Cached {
	c := &Cached{}
	c.silo = cmpnts.NewConcurrentSilo(func() any {
		return c
	})
	tk := worlds.RegisterTimer(c.onTimerLoop, nil, 1*1000, 1*1000)

	tk.Start()
	return c
}

type CacheDuetime interface {
	GetDueTime() time.Time
}

type Cacheblock[T any] struct {
	value T
	due   time.Time
}

func (c *Cacheblock[T]) Awake(ft *cmpnts.Feature) {
}

func (c *Cacheblock[T]) GetValue() T {
	return c.value
}

func (c *Cacheblock[T]) GetDueTime() time.Time {
	return c.due
}

type Cached struct {
	silo *cmpnts.Silo
}

func (c *Cached) onTimerLoop(keeper *worlds.Timerkeeper, args any) {
	timeoutComponentMarks, err := c.silo.SelectComponentRM(func(mark string, c cmpnts.Component) bool {

		cb, ok := c.(CacheDuetime)
		if ok {
			return false
		}

		t := cb.GetDueTime()
		u := worlds.WorldTime.CurrentTime()
		if t.Compare(u) <= 0 {
			return true
		}

		return false
	})

	if err != nil {
		return
	}

	for _, v := range timeoutComponentMarks {
		c.silo.DelComponentM(v)
	}

}

func (c *Cached) Add[T any](mark string, item T, timeoutms uint16) error {
	_, e := c.silo.AddComponentM(mark, func() cmpnts.Component {
		return &Cacheblock[T]{
			value: item,
			due:   worlds.WorldTime.GetNextTimingMilliseconds(int64(timeoutms)),
		}
	})

	return e
}

func (cache *Cached) Pop[T any](mark string) (T, error) {
	c, e := cache.silo.DelComponentMARC(mark, nil)
	if e != nil {
		var zero T
		return zero, e
	}

	if c == nil {
		var zero T
		return zero, errors.New("The item was not found.")
	}

	cb, ok := c.(*Cacheblock[T])
	if !ok {
		var zero T
		return zero, errors.New("Not of the specified type.")
	}

	return cb.GetValue(), nil
}
