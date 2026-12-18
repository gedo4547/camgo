package runtime

import (
	"strconv"

	"github.com/gedo4547/camgo/actors"
	"github.com/gedo4547/camgo/addresses"
	"github.com/gedo4547/camgo/metrics"
	"github.com/gedo4547/camgo/metrics/machine"
	"github.com/gedo4547/camgo/utility"

	"github.com/gedo4547/camgo/cluster"
	"github.com/gedo4547/camgo/cmpnts"
	"github.com/gedo4547/camgo/defaults"
	"github.com/gedo4547/camgo/logger"

	"errors"
	"os"
	"runtime"
	"time"

	"github.com/gedo4547/camgo/remote"
	"github.com/gedo4547/camgo/support"
	"github.com/gedo4547/camgo/wraps"
)

var configure = func(silo *cmpnts.Silo) {
	silo.AddComponentT(func() *support.Times {
		return &support.Times{}
	})
	silo.AddComponentT(func() *support.Output {
		return &support.Output{}
	})
	silo.AddComponentT(func() *support.Input {
		return &support.Input{}
	})
	silo.AddComponentT(func() *support.Produce {
		return &support.Produce{}
	})
	silo.AddComponentT(func() *support.Asyncs {
		return &support.Asyncs{}
	})
	silo.AddComponentT(func() *support.Tasks {
		return &support.Tasks{}
	})
	silo.AddComponentT(func() *support.Fleet {
		return &support.Fleet{}
	})
}

func NewRuntime(opt *RuntimeOptions) *ActorRuntime {
	opt = checkoutRuntimeOptions(opt)
	loggerConfig := logger.NewLoggerConfig(opt.LoggerOptions.writer, opt.LoggerOptions.level)

	ar := &ActorRuntime{}
	carrier := func() any {
		return ar
	}

	ar.opt = opt
	ar.addr = opt.Address
	ar.silo = cmpnts.NewConcurrentSilo(carrier)
	ar.system = actors.NewSystem(actors.ActorSystemOptions{
		Addr:      opt.Address,
		LogConfig: loggerConfig,
		Uac:       configure,
		Sac:       configure,
	})

	addActor(ar, opt)

	ar.produce, _ = ar.silo.AddComponentT(func() *RuntimeProduce {
		return &RuntimeProduce{}
	})
	ar.detector, _ = ar.silo.AddComponentT(func() *cluster.ClusterDetector {
		return &cluster.ClusterDetector{}
	})
	ar.silo.AddComponentT(func() *cluster.ClusterMaster {
		return cluster.NewClusterMaster(ar.system)
	})

	if opt.RemoteOptions == nil {
		ar.server = nil
	} else {
		serverOpt := remote.NewServerOptions(int32(opt.RemoteOptions.bind))
		ar.server = remote.NewServer(ar.system, serverOpt)
		if opt.RemoteOptions.clusterProvider == nil {
			panic(errors.New("clusterProvider is null"))
		}
		ar.provider = opt.RemoteOptions.clusterProvider
	}
	return ar
}

func addActor(ar *ActorRuntime, opt *RuntimeOptions) {
	act, _ := ar.system.GetSystSpawn().AddActor(defaults.MainActorName, func(silo *cmpnts.Silo) {
		silo.AddComponentT(func() *RuntimeMainor {
			return &RuntimeMainor{}
		})
	})
	for {
		m, _ := act.GetSilo().GetComponentT[*RuntimeMainor]()
		if m == nil {
			time.Sleep(10 * time.Millisecond)
		} else {
			ar.mainor = m
			break
		}
	}
}

func checkoutRuntimeOptions(opt *RuntimeOptions) *RuntimeOptions {
	if opt == nil {
		opt = &RuntimeOptions{}
	}
	if opt.Address == addresses.EmptyAddress {
		opt.Address = addresses.NewAddress("default", "any")
	}
	if opt.LoggerOptions == nil {
		opt.LoggerOptions = NewLoggerOptions().MinlevelWithDBG().SetWriter(os.Stdout)
	}
	if opt.MetricsOptions == nil {
		opt.MetricsOptions.pefreshPeriodms = 15 * 1000
		opt.MetricsOptions.huburl = ""
		opt.MetricsOptions.collector = &machine.DefaultMachineEnvCollector{}
	}
	return opt
}

type ActorRuntime struct {
	opt      *RuntimeOptions
	addr     addresses.Address
	system   *actors.ActorSystem
	silo     *cmpnts.Silo
	produce  *RuntimeProduce
	detector *cluster.ClusterDetector
	mainor   *RuntimeMainor
	server   *remote.GrpcServer
	provider cluster.ClusterProvider
}

func (ar *ActorRuntime) GetAddress() addresses.Address {
	return ar.addr
}

func (ar *ActorRuntime) GetSystem() *actors.ActorSystem {
	return ar.system
}

func (ar *ActorRuntime) GetProduce() *RuntimeProduce {
	return ar.produce
}

func (ar *ActorRuntime) GetDetector() *cluster.ClusterDetector {
	return ar.detector
}

func (ar *ActorRuntime) GetActorwrap() *wraps.Actorwrap {
	return ar.mainor.GetActorwrap()
}

func (ar *ActorRuntime) Start() error {
	for {
		if ar.mainor.GetActorwrap() == nil {
			runtime.Gosched()
		} else {
			break
		}
	}
	bindEndpoint := "unbound"
	if ar.server != nil {
		err := ar.server.Start()
		if err != nil {
			return err
		}
		cm, _ := ar.silo.GetComponentT[*cluster.ClusterMaster]()
		bindEndpoint = ar.server.GetBindEndpoint()
		ip, port, err := utility.GetEndpoint(bindEndpoint)
		if err != nil {
			return err
		}
		bindEndpoint = ip + ":" + strconv.Itoa(port)
		err = ar.provider.Start(bindEndpoint, cm)
		if err != nil {
			return err
		}
	}
	loggerConfig := logger.NewLoggerConfig(ar.opt.LoggerOptions.writer, ar.opt.LoggerOptions.level)
	log := logger.NewLogger(loggerConfig)
	metricsCollector := metrics.NewMetricsCollector(metrics.MetricsOptions{
		Huburl:          ar.opt.MetricsOptions.huburl,
		BindEndpoint:    bindEndpoint,
		PefreshPeriodms: ar.opt.MetricsOptions.pefreshPeriodms,
		System:          ar.system,
		EnvCollector:    ar.opt.MetricsOptions.collector,
		Logger:          log,
	})
	metricsCollector.Start()
	ar.system.GetDepend().Add(defaults.MetricsDepend, metricsCollector)

	return nil
}

func (ar *ActorRuntime) Stop() {
	ar.system.Stop()
	ar.silo.Clear()
	if ar.server != nil {
		ar.server.Stop()
		ar.provider.Stop()
	}
}
