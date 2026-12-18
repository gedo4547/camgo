package main

import (
	"os"
	"time"

	"github.com/gedo4547/camgo/addresses"
	"github.com/gedo4547/camgo/cluster"
	"github.com/gedo4547/camgo/cluster/consul"
	"github.com/gedo4547/camgo/cmpnts"
	"github.com/gedo4547/camgo/convert"
	"github.com/gedo4547/camgo/examples/remote_ivk/message"
	"github.com/gedo4547/camgo/metrics/machine"
	"github.com/gedo4547/camgo/protos"
	"github.com/gedo4547/camgo/runtime"
	"github.com/gedo4547/camgo/wraps"
)

var ar *runtime.ActorRuntime = nil

func main() {
	protos.Initialize()
	opt := &runtime.RuntimeOptions{}
	opt.Address = addresses.NewAddress("jianjie", "22")
	opt.LoggerOptions = runtime.NewLoggerOptions().
		MinlevelWithDBG().
		SetWriter(os.Stdout)
	opt.MetricsOptions = runtime.NewMetricsCollectorOptions().
		SetRefreshPeriod(5 * 1000).
		SetEnvironmentCollector(&machine.DefaultMachineEnvCollector{})
	opt.RemoteOptions = runtime.NewRemoteOptions().
		SetBindEndpoint(20002).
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

	rt.GetProduce().AddActor("2", func(silo *cmpnts.Silo) {
		silo.AddComponentT(func() *ActorT2 {
			return &ActorT2{}
		})
	})

	rt.GetDetector().AddClusterListenerC("jianjie", func(addr addresses.Address, state cluster.ClusterState) {
		println(addr.String() + "-----state:" + convert.BoolToString(state.IsActive()))
	})
	println("启动完成")

	for {
		time.Sleep(1)
	}
}

type ActorT2 struct {
	act *wraps.Actorwrap
}

// Awake implements [cmpnts.Component].
func (a *ActorT2) Awake(ft *cmpnts.Feature) {
	a.act, _ = wraps.NewActorwrapFT(ft)
}

// Start implements [cmpnts.Startable].
func (a *ActorT2) Start(args any) {
	message.Call.Receive(a.act, func(context wraps.Calltextwrap[*message.CallDataReq, *message.CallDataRes]) { a.onCall(context) })
}

func (a *ActorT2) onCall(context wraps.Calltextwrap[*message.CallDataReq, *message.CallDataRes]) {
	println("收到请求：", context.GetMessage().GetValue().CallstrReq1)
	context.RespondVal(&message.CallDataRes{CallstrRes1: "你好呀，健捷，哈哈哈哈哈哈"})
}

// Stop implements [cmpnts.Stoppable].
func (a *ActorT2) Stop(args any) {

}
