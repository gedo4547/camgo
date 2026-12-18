package main

import (
	"os"
	"time"

	"github.com/gedo4547/camgo/addresses"
	"github.com/gedo4547/camgo/cmpnts"
	"github.com/gedo4547/camgo/metrics/machine"
	"github.com/gedo4547/camgo/runtime"
	"github.com/gedo4547/camgo/wraps"

	"github.com/rs/zerolog"
)

var ar *runtime.ActorRuntime = nil

func main() {
	opt := &runtime.RuntimeOptions{}
	opt.Address = addresses.NewAddress("jianjie", "shabi")
	opt.LoggerOptions = runtime.NewLoggerOptions().
		MinlevelWithDBG().
		SetWriter(os.Stdout)
	opt.MetricsOptions = runtime.NewMetricsCollectorOptions().
		SetRefreshPeriod(5 * 1000).
		SetEnvironmentCollector(&machine.DefaultMachineEnvCollector{})
	rt := runtime.NewRuntime(opt)
	ar = rt
	ar.Start()

	println("启动完成")
	ar.GetProduce().AddActor("1", func(silo *cmpnts.Silo) {
		silo.AddComponentT(func() *Actor1 {
			return &Actor1{}
		})
	})

	for {
		time.Sleep(1)
	}
}

type Actor1 struct {
	act    *wraps.Actorwrap
	logger *zerolog.Logger
}

// Awake implements [cmpnts.Component].
func (a *Actor1) Awake(ft *cmpnts.Feature) {
	println("awake")
	a.act, _ = wraps.NewActorwrapFT(ft)
	a.logger = a.act.CreateLogger()
}

// Start implements [cmpnts.Startable].
func (a *Actor1) Start(args any) {
	println("start")
	a.NextTask()
	// a.TimerTask()
}

func (a *Actor1) NextTask() {
	ok, err := a.act.GetTasks().TryNext(func() {
		println("TryNext")
		if a.logger.Error().Enabled() {
			a.logger.Error().Msg("TryNext 执行")
		}
	})
	if err != nil {
		println("err :" + err.Error())
	}
	if !ok {
		println("next no ok")
	}
}

func (a *Actor1) TimerTask() {
	ok, err := a.act.GetTasks().TryTimerAP(2*1000, 2*1000, "jianjie", func(args any) {
		v, ok := args.(string)
		if ok {
			if a.logger.Error().Enabled() {
				a.logger.Error().Msg(v)
			}
		}
	})

	if err != nil {
		println(err.Error())
	}

	if !ok {
		println("timer no ok")
	}
}

// Stop implements [cmpnts.Stoppable].
func (a *Actor1) Stop(args any) {

}
