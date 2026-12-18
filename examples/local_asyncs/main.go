package main

import (
	"os"
	"time"

	"github.com/gedo4547/camgo/addresses"
	"github.com/gedo4547/camgo/cmpnts"
	"github.com/gedo4547/camgo/commons"
	"github.com/gedo4547/camgo/metrics/machine"
	"github.com/gedo4547/camgo/runtime"
	"github.com/gedo4547/camgo/support"
	"github.com/gedo4547/camgo/wraps"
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
	act *wraps.Actorwrap
}

// Awake implements [cmpnts.Component].
func (a *Actor1) Awake(ft *cmpnts.Feature) {
	a.act, _ = wraps.NewActorwrapFT(ft)
}

// Start implements [cmpnts.Startable].
func (a *Actor1) Start(args any) {
	k, err := a.act.GetAsyncs().Tempipe(5*1000, func(result commons.OpResult[int32]) {
		println("tempipe result:", result.GetValue())
	})
	if err != nil {
		println("tempipe error:", err)
	}
	a.act.GetAsyncs().Job(&Asyncer{Keeper: k}, "")
}

// Stop implements [cmpnts.Stoppable].
func (a *Actor1) Stop(args any) {

}

type Asyncer struct {
	Keeper *support.TempipeKeeper[int32]
}

// Execute implements [support.JobExecutor].
func (a *Asyncer) Execute(args any) {
	time.Sleep(time.Second * 2)
	a.Keeper.SendVal(1999)
}
