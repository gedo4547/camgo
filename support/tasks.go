package support

import (
	"errors"
	"sync"

	"github.com/gedo4547/camgo/actors"
	"github.com/gedo4547/camgo/cmpnts"
	"github.com/gedo4547/camgo/worlds"
)

var taskPool sync.Pool = sync.Pool{New: func() any {
	return &nextTask{}
}}

type Tasks struct {
	ft *cmpnts.Feature
}

func (t *Tasks) Awake(ft *cmpnts.Feature) {
	t.ft = ft
	if v, o := t.ft.GetCarrierT[*actors.Actoress](); o {
		v.GetRcvChannel().AddPipeline(t.rcv)
	}
}

func (t *Tasks) rcv(item any) bool {
	if v, o := item.(*nextTask); o {
		v.fn(v.args)
		taskPool.Put(v)
		return true
	}
	return false
}

func (t *Tasks) Start(args any) {
}

func (t *Tasks) Stop(args any) {
}

func (t *Tasks) TryNext(fn func()) (bool, error) {
	if fn == nil {
		return false, errors.New("fn is null")
	}
	return t.TryNextA(func(args any) {
		fn()
	}, nil)
}

func (t *Tasks) TryNextA(fn func(args any), agrs any) (bool, error) {
	val, _ := t.ft.GetCarrierT[*actors.Actoress]()
	if !val.GetActive() {
		return false, nil
	}
	if fn == nil {
		return false, errors.New("fn is null")
	}
	if a, o := t.ft.GetCarrierT[*actors.Actoress](); o {
		task := taskPool.Get()
		if v, o := task.(*nextTask); o {
			v.args = agrs
			v.fn = fn
			b := a.Write(task)
			return b, nil
		}
	}
	return false, errors.New("Unexpected carrier type")
}

func (t *Tasks) TryTimer(duems int32, fn func()) (bool, error) {
	if fn == nil {
		return false, errors.New("fn is null")
	}
	return t.TryTimerA(duems, nil, func(args any) { fn() })
}

func (t *Tasks) TryTimerA(duems int32, args any, fn func(args any)) (bool, error) {
	if fn == nil {
		return false, errors.New("fn is null")
	}
	return t.TryTimerAP(duems, -1, args, fn)
}

func (t *Tasks) TryTimerP(duems int32, periodms int32, fn func()) (bool, error) {
	if fn == nil {
		return false, errors.New("fn is null")
	}
	return t.TryTimerAP(duems, periodms, nil, func(args any) { fn() })
}

func (t *Tasks) TryTimerAP(duems int32, periodms int32, args any, fn func(args any)) (bool, error) {
	val, _ := t.ft.GetCarrierT[*actors.Actoress]()
	if !val.GetActive() {
		return false, nil
	}
	if fn == nil {
		return false, errors.New("fn is null")
	}
	k := worlds.RegisterTimer(func(keeper *worlds.Timerkeeper, args any) {
		if b, _ := t.TryNextA(fn, args); b {
			keeper.RefreshNextTime()
		} else {
			keeper.Release()
		}
	}, args, duems, periodms)
	k.Start()
	return true, nil
}

type nextTask struct {
	fn   func(args any)
	args any
}
