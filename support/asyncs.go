package support

import (
	"errors"

	"github.com/gedo4547/camgo/actors"
	"github.com/gedo4547/camgo/addresses"
	"github.com/gedo4547/camgo/cmpnts"
	"github.com/gedo4547/camgo/collections"
	"github.com/gedo4547/camgo/commons"
	"github.com/gedo4547/camgo/loops"
)

var (
	max_size uint32                                   = 4 * 1024
	pool     *collections.ConcurrentQueue[*Jobrunner] = collections.NewConcurrentQueue[*Jobrunner](1024)
)

type TempipeResponseDelegate[TResponse any] func(result commons.OpResult[TResponse])

type TempipeKeeper[TResponse any] struct {
	id         commons.SuId
	startpoint addresses.PID
	responds   *actors.Responds
}

func (tk TempipeKeeper[TResponse]) SendVal(response TResponse) error {
	return tk.send(response)
}

func (tk TempipeKeeper[TResponse]) SendErr(err error) error {
	return tk.send(err)
}

func (tk TempipeKeeper[TResponse]) send(o any) error {
	if tk.id.IsEmpty() {
		return errors.New("TempipeKeeper has expired")
	}

	defer func() {
		tk.id = commons.EmptySuId
	}()

	return tk.responds.Respond(tk.id, o)
}

func getJobrunner() *Jobrunner {
	if val, ok := pool.TryDequeue(); ok {
		return val
	}
	return newJobrunner(func(jr *Jobrunner) {
		onJobrunnerComplete(jr)
	})
}

func onJobrunnerComplete(jr *Jobrunner) {
	if pool.TryEnqueue(jr) {
		jr.Clear()
	} else {
		jr.Stop()
	}
}

func newJobrunner(completefn func(*Jobrunner)) *Jobrunner {
	j := &Jobrunner{}
	j.loop = loops.NewPostLoop(max_size, j.rcv, j.drn)
	j.completefn = completefn
	return j
}

type JobExecutor interface {
	Execute(args any)
}

type Jobrunner struct {
	Executable JobExecutor
	loop       *loops.PostLoop
	completefn func(*Jobrunner)
}

func (j *Jobrunner) rcv(args any) {
	if j.Executable != nil {
		j.Executable.Execute(args)
	}
	j.completefn(j)
}

func (j *Jobrunner) drn(args any) {
}

func (j *Jobrunner) Write(o any) bool {
	return j.loop.Write(o)
}

func (j *Jobrunner) Clear() {
	j.Executable = nil
}

func (j *Jobrunner) Stop() {
	j.loop.Stop()
	j.Executable = nil
	j.completefn = nil
}

type Asyncs struct {
	ft *cmpnts.Feature
}

// Awake implements [cmpnts.Component].
func (a *Asyncs) Awake(ft *cmpnts.Feature) {
	a.ft = ft
}

func (a *Asyncs) Job(job JobExecutor, args any) error {
	if job == nil {
		return errors.New("executable is null")
	}
	runner := getJobrunner()
	runner.Executable = job
	if runner.Write(args) {
		return nil
	}
	return errors.New("Write failed")
}

func (t *Asyncs) Tempipe[TResponse any](timeoutms uint32, fn TempipeResponseDelegate[TResponse]) (*TempipeKeeper[TResponse], error) {
	if fn == nil {
		return nil, errors.New("fn is null")
	}

	a, _ := t.ft.GetCarrierT[*actors.Actoress]()
	id := commons.NewSuId()
	nfn := func(result commons.OpResult[any]) {
		if e := result.GetError(); e != nil {
			fn(commons.NewResultErr[TResponse](e))
			return
		}

		if v, ok := result.GetValue().(TResponse); ok {
			fn(commons.NewResultVal(v))
			return
		}

		fn(commons.NewResultErr[TResponse](errors.New("Types of accidents")))
	}

	for {
		keeper := &TempipeKeeper[TResponse]{
			id:         id,
			startpoint: a.GetPID(),
			responds:   a.GetSystem().GetResponds(),
		}
		if a.GetSystem().GetResponds().RegisterRespondKeeper(id, a.GetPID(), timeoutms, nfn) {
			return keeper, nil
		}
	}
}
