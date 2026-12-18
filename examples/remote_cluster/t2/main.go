package main

import (
	"os"
	"time"

	"github.com/gedo4547/camgo/addresses"
	"github.com/gedo4547/camgo/cluster"
	"github.com/gedo4547/camgo/cluster/consul"
	"github.com/gedo4547/camgo/convert"
	"github.com/gedo4547/camgo/metrics/machine"
	"github.com/gedo4547/camgo/protos"
	"github.com/gedo4547/camgo/runtime"
)

var ar *runtime.ActorRuntime = nil

func init() {
	println("main t1 init()")

}

func main() {
	protos.Initialize()
	opt := &runtime.RuntimeOptions{}
	opt.Address = addresses.NewAddress("jianjie", "----2")
	opt.LoggerOptions = runtime.NewLoggerOptions().
		MinlevelWithDBG().
		SetWriter(os.Stdout)
	opt.MetricsOptions = runtime.NewMetricsCollectorOptions().
		SetRefreshPeriod(5 * 1000).
		SetMetricsHuburl("192.168.10.252:8080").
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

	rt.GetDetector().AddClusterListenerC("jianjie", func(addr addresses.Address, state cluster.ClusterState) {
		println(addr.String() + "-----state:" + convert.BoolToString(state.IsActive()))
	})
	println("启动完成")

	for {
		time.Sleep(1)
	}
}
