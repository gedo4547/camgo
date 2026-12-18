package main

import (
	"os"
	"time"

	"github.com/gedo4547/camgo/addresses"
	"github.com/gedo4547/camgo/agreements"
	"github.com/gedo4547/camgo/cmpnts"
	"github.com/gedo4547/camgo/commons"
	"github.com/gedo4547/camgo/metrics/machine"
	"github.com/gedo4547/camgo/protos"
	"github.com/gedo4547/camgo/runtime"
	"github.com/gedo4547/camgo/wraps"
)

var ar *runtime.ActorRuntime = nil
var (
	Tell *agreements.AgreementTell[string]         = agreements.NewAgreementTell[string]()
	Call *agreements.AgreementCall[string, string] = agreements.NewAgreementCall[string, string]()
)

func main() {
	protos.Initialize()
	opt := &runtime.RuntimeOptions{}
	opt.Address = addresses.NewAddress("jianjie", "shabi")
	opt.LoggerOptions = runtime.NewLoggerOptions().
		MinlevelWithDBG().
		SetWriter(os.Stdout)
	opt.MetricsOptions = runtime.NewMetricsCollectorOptions().
		SetMetricsHuburl("").
		SetRefreshPeriod(5 * 1000).
		SetEnvironmentCollector(&machine.DefaultMachineEnvCollector{})
	rt := runtime.NewRuntime(opt)
	ar = rt
	ar.Start()

	println("启动完成")

	pid1, _ := ar.GetProduce().AddActor("1", func(silo *cmpnts.Silo) {
		silo.AddComponentT(func() *Actor1 {
			return &Actor1{}
		})
	})

	ar.GetProduce().AddActor("2", func(silo *cmpnts.Silo) {
		silo.AddComponentT(func() *Actor2 {
			return &Actor2{}
		})
	})

	err := Tell.Tell(ar.GetActorwrap(), pid1, "jjjjj")
	if err != nil {
		println(err)
	}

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
	Tell.Receive(a.act, func(context wraps.Telltextwrap[string]) { a.onTell(context) })
}

func (a *Actor1) onTell(context wraps.Telltextwrap[string]) {
	result := context.GetMessage()
	if result.GetError() != nil {
		println(result.GetError())
	} else {
		println(result.GetValue())
	}

	pid, _ := a.act.GetProduce().GetActor("2")

	Call.Call(a.act, pid, "jianjie", 15*1000, func(result commons.OpResult[string]) {
		println(result.GetValue())
	})
}

// Stop implements [cmpnts.Stoppable].
func (a *Actor1) Stop(args any) {

}

type Actor2 struct {
	act *wraps.Actorwrap
}

// Awake implements [cmpnts.Component].
func (a *Actor2) Awake(ft *cmpnts.Feature) {
	a.act, _ = wraps.NewActorwrapFT(ft)
}

// Start implements [cmpnts.Startable].
func (a *Actor2) Start(args any) {
	Call.Receive(a.act, func(context wraps.Calltextwrap[string, string]) { a.onCall(context) })
}

func (a *Actor2) onCall(context wraps.Calltextwrap[string, string]) {
	context.RespondVal(context.GetMessage().GetValue())
}

// Stop implements [cmpnts.Stoppable].
func (a *Actor2) Stop(args any) {

}
