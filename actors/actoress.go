package actors

import (
	"reflect"

	"github.com/gedo4547/camgo/addresses"
	"github.com/gedo4547/camgo/cmpnts"
	"github.com/gedo4547/camgo/loops"
)

func newActoress1(addr addresses.Address, size uint32, sysp func() *ActorSystem) *Actoress {
	return newActoress(addresses.NewPID(addr, 0, ""), size, sysp)
}

func newActoress(pid addresses.PID, size uint32, sysp func() *ActorSystem) *Actoress {
	actor := &Actoress{}
	actor.pid = pid
	actor.runing = true
	actor.sysp = sysp
	actor.loop = loops.NewPostLoop(size, actor.rcv, actor.drn)
	actor.rcvchan = NewTaskChannel()
	actor.drnchan = NewTaskChannel()

	actor.silo = cmpnts.NewSilo(func() any {
		return actor
	})
	return actor
}

type Actoress struct {
	pid     addresses.PID
	runing  bool
	loop    *loops.PostLoop
	sysp    func() *ActorSystem
	silo    *cmpnts.Silo
	rcvchan *TaskChannel
	drnchan *TaskChannel
}

func (a *Actoress) GetActive() bool {
	return a.runing
}

func (a *Actoress) GetSystem() *ActorSystem {
	return a.sysp()
}

func (a *Actoress) GetAddress() addresses.Address {
	return a.pid.GetAddress()
}

func (a *Actoress) GetPID() addresses.PID {
	return a.pid
}

func (a *Actoress) GetCount() uint32 {
	return a.loop.GetCount()
}

func (a *Actoress) GetRcvChannel() *TaskChannel {
	return a.rcvchan
}

func (a *Actoress) GetDrnChannel() *TaskChannel {
	return a.drnchan
}

func (a *Actoress) GetSilo() *cmpnts.Silo {
	return a.silo
}

func (a *Actoress) rcv(o any) {
	switch msg := o.(type) {
	case *startEvent:
		a.start(msg)
	case *stopEvent:
		a.stop()
	default:
		a.Read(o)
	}
}

func (a *Actoress) drn(o any) {
	a.drnchan.Execute(o)
}

func (a *Actoress) Read(o any) {
	if !a.rcvchan.Execute(o) {
		println("notfind:", reflect.TypeOf(o).String())
	}
}

func (a *Actoress) Write(o any) bool {
	if o == nil {
		return false
	}
	if !a.runing {
		return false
	}
	return a.loop.Write(o)
}

func (a *Actoress) start(se *startEvent) {
	se.fn(a.silo)
}

func (a *Actoress) stop() {
	a.runing = false
	a.loop.Stop()
	a.silo.Clear()
}
