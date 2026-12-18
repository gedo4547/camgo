package main

import (
	"os"
	"time"

	"github.com/gedo4547/camgo/actors"
	"github.com/gedo4547/camgo/addresses"
	"github.com/gedo4547/camgo/cmpnts"
	"github.com/gedo4547/camgo/convert"
	"github.com/gedo4547/camgo/metrics/machine"
	"github.com/gedo4547/camgo/runtime"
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
	for i := 0; i < 10; i++ {
		ar.GetProduce().AddActor(convert.SignedIntegerToStringD10(i), func(silo *cmpnts.Silo) {
			silo.AddComponentT(func() *Actor1 {
				return &Actor1{}
			})
		})
	}

	time.Sleep(10 * time.Second)

	for i := 0; i < 10; i++ {
		ar.GetProduce().RemoveActor(convert.SignedIntegerToStringD10(i))
	}

	for {
		time.Sleep(1)
	}
}

type Actor1 struct {
	ft *cmpnts.Feature
}

// Awake implements [cmpnts.Component].
func (a *Actor1) Awake(ft *cmpnts.Feature) {
	a.ft = ft
}

// Start implements [cmpnts.Startable].
func (a *Actor1) Start(args any) {
	val, _ := a.ft.GetCarrierT[*actors.Actoress]()
	println("Start:", val.GetPID().String())
}

// Stop implements [cmpnts.Stoppable].
func (a *Actor1) Stop(args any) {
	val, _ := a.ft.GetCarrierT[*actors.Actoress]()
	println("Stop:", val.GetPID().String())
}
