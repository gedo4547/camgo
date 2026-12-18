package loops

import (
	"camgo/collections"
	"camgo/commons"
	"sync/atomic"
	"time"
)

func NewTimeLoopMS(periodms uint32) *TimeLoop {
	return NewTimeLoopDur(time.Duration(periodms) * time.Millisecond)
}

func NewTimeLoopDur(period time.Duration) *TimeLoop {
	t := &TimeLoop{
		dic:    collections.NewConcurrentDictionary[commons.SuId, func()](),
		period: period,
	}
	t.run()
	return t
}

type TimeLoop struct {
	dic     collections.Dict[commons.SuId, func()]
	period  time.Duration
	stopped atomic.Bool
}

func (t *TimeLoop) run() {
	go func() {
		ticker := time.NewTicker(t.period)
		defer ticker.Stop()

		for range ticker.C {
			if t.stopped.Load() {
				t.dic.Clear()
				return
			}

			all := t.dic.All()
			for _, v := range all {
				v()
			}
		}
	}()
}

func (t *TimeLoop) AddListener(fn func()) commons.SuId {
	for {
		id := commons.NewSuId()
		if t.dic.TryAdd(id, fn) {
			return id
		}
	}
}

func (t *TimeLoop) DelListener(id commons.SuId) bool {
	_, ok := t.dic.TryRemove(id)
	return ok
}

func (t *TimeLoop) Stop() {
	t.stopped.Store(true)
}
