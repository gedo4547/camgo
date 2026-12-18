package worlds

import (
	"sync/atomic"

	"github.com/gedo4547/camgo/commons"
	"github.com/gedo4547/camgo/loops"
)

var timerLoop *loops.TimeLoop = loops.NewTimeLoopMS(5)
var timerPostLoop *loops.PostLoop = runTimerPostLoop()
var infinite_timespan int64 = -1

func runTimerPostLoop() *loops.PostLoop {
	l := loops.NewPostLoop(512, rcvTimerPost, drnTimerPost)
	return l
}

func rcvTimerPost(item any) {
	if v, o := item.(func()); o {
		v()
	}
}

func drnTimerPost(item any) {

}

func RegisterTimer(fn func(keeper *Timerkeeper, args any), args any, duems int32, periodms int32) *Timerkeeper {
	keeper := &Timerkeeper{
		fn:       fn,
		args:     args,
		duems:    duems,
		periodms: periodms,
	}
	keeper.timer = NewTimer(keeper.onTimerDue)
	return keeper
}

type Timerkeeper struct {
	fn       func(keeper *Timerkeeper, args any)
	args     any
	duems    int32
	periodms int32
	timer    *Timer
}

func (tk *Timerkeeper) Start() {
	tk.timer.Change(int32(tk.duems), int32(infinite_timespan))
}

func (tk *Timerkeeper) onTimerDue() {
	if tk.fn != nil {
		tk.fn(tk, tk.args)
	}
}

func (tk *Timerkeeper) RefreshNextTime() bool {
	if tk.periodms <= 0 {
		tk.Release()
		return false
	} else {
		tk.timer.Change(int32(tk.periodms), int32(infinite_timespan))
		return true
	}
}

func (tk *Timerkeeper) Release() {
	tk.timer.Change(int32(infinite_timespan), int32(infinite_timespan))
	tk.timer.Release()
}

func NewTimer(fn func()) *Timer {
	t := &Timer{
		fn: fn,
	}
	t.nextTimestamp.Store(infinite_timespan)
	t.loopId = timerLoop.AddListener(t.update)
	return t
}

type Timer struct {
	loopId        commons.SuId
	periodms      atomic.Int32
	nextTimestamp atomic.Int64
	fn            func()
}

func (t *Timer) Change(due int32, period int32) {
	t.periodms.Store(period)
	t.nextTimestamp.Store(WorldTime.GetNextTimestampMilliseconds(int64(due)))
}

func (f *Timer) update() {
	t_next := f.nextTimestamp.Load()
	if t_next == infinite_timespan {
		return
	}

	t := WorldTime.GetTime(f.nextTimestamp.Load())
	u := WorldTime.CurrentTime()
	if t.Compare(u) <= 0 {
		if f.periodms.Load() == int32(infinite_timespan) {
			f.nextTimestamp.Store(int64(infinite_timespan))
		} else {
			timestamp := WorldTime.GetNextTimestampMilliseconds(int64(f.periodms.Load()))
			f.nextTimestamp.Store(int64(timestamp))
		}
		timerPostLoop.Write(f.fn)
	}
}

func (t *Timer) Release() {
	go func() {
		t.nextTimestamp.Store(infinite_timespan)
		timerLoop.DelListener(t.loopId)
	}()
}
