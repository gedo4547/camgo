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
	a.act, _ = wraps.NewActorwrapFT(ft)
	a.logger = a.act.CreateLogger()
}

// Start implements [cmpnts.Startable].
func (a *Actor1) Start(args any) {
	a.act.GetTasks().TryTimerP(1*1000, 1*1000, func() { a.onTimer() })
}

func (a *Actor1) onTimer() {
	t := a.act.GetTimes().CurrentTime()
	if a.logger.Error().Enabled() {
		a.logger.Error().Msg(t.Format("2006-01-02 15:04:05 MST"))
	}
}
