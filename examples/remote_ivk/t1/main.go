package main

import (
	"os"
	"time"

	"github.com/gedo4547/camgo/addresses"
	"github.com/gedo4547/camgo/cluster"
	"github.com/gedo4547/camgo/cluster/consul"
	"github.com/gedo4547/camgo/cmpnts"
	"github.com/gedo4547/camgo/commons"
	"github.com/gedo4547/camgo/convert"
	"github.com/gedo4547/camgo/examples/remote_ivk/message"
	"github.com/gedo4547/camgo/metrics/machine"
	"github.com/gedo4547/camgo/protos"
	"github.com/gedo4547/camgo/runtime"
	"github.com/gedo4547/camgo/wraps"
)

// var Tell *agreements.AgreementTell[*message.TellData] = agreements.NewAgreementTell[*message.TellData]()

var ar *runtime.ActorRuntime = nil

func main() {
	protos.Initialize()
	opt := &runtime.RuntimeOptions{}
	opt.Address = addresses.NewAddress("jianjie", "11")
	opt.LoggerOptions = runtime.NewLoggerOptions().
		MinlevelWithDBG().
		SetWriter(os.Stdout)
	opt.MetricsOptions = runtime.NewMetricsCollectorOptions().
		SetRefreshPeriod(5 * 1000).
		SetEnvironmentCollector(&machine.DefaultMachineEnvCollector{})
	opt.RemoteOptions = runtime.NewRemoteOptions().
		SetBindEndpoint(20001).
		SetClusterDiscover(consul.NewConsulProvider(
			consul.NewConsulOptions("127.0.0.1:8500", 3*1000, 5*1000, 60*1000, "jianjie"),
			func(clusterId string, serviceId string) bool {
				return true
			}))
	rt := runtime.NewRuntime(opt)
	ar = rt
	err := ar.Start()
	if err != nil {
		println(err.Error())
		return
	}

	rt.GetDetector().AddClusterListenerC("jianjie", func(addr addresses.Address, state cluster.ClusterState) {
		println(addr.String() + "-----state:" + convert.BoolToString(state.IsActive()))
		pid, _ := ar.GetProduce().AddActor("1", func(silo *cmpnts.Silo) {
			silo.AddComponentT(func() *ActorT1 {
				return &ActorT1{}
			})
		})
		message.Tell.Tell(ar.GetActorwrap(), pid, &message.TellData{Tellstr1: "你好"})

	})
	println("启动完成")

	for {
		time.Sleep(1)
	}
}

type ActorT1 struct {
	act *wraps.Actorwrap
}

// Awake implements [cmpnts.Component].
func (a *ActorT1) Awake(ft *cmpnts.Feature) {
	a.act, _ = wraps.NewActorwrapFT(ft)
}

// Start implements [cmpnts.Startable].
func (a *ActorT1) Start(args any) {
	message.Tell.Receive(a.act, func(context wraps.Telltextwrap[*message.TellData]) { a.onTell(context) })
}

func (a *ActorT1) onTell(context wraps.Telltextwrap[*message.TellData]) {
	println("收到tell:", context.GetMessage().GetValue().Tellstr1)
	message.Call.Call(a.act, addresses.NewUserPID(addresses.NewAddress("jianjie", "22"), "2"), &message.CallDataReq{CallstrReq1: "hahahah"}, 15*1000, func(result commons.OpResult[*message.CallDataRes]) {
		if result.GetError() != nil {
			println("收到响应错误：", result.GetError().Error())
		} else {
			println("收到响应数据：", result.GetValue().CallstrRes1)
		}
	})
}

// Stop implements [cmpnts.Stoppable].
func (a *ActorT1) Stop(args any) {

}
