package actors

import (
	"github.com/gedo4547/camgo/addresses"
	"github.com/gedo4547/camgo/cmpnts"
	"github.com/gedo4547/camgo/depends"
	"github.com/gedo4547/camgo/logger"

	"github.com/rs/zerolog"
)

type ActorSystemOptions struct {
	Addr      addresses.Address
	LogConfig *logger.LoggerConfig
	Uac       func(silo *cmpnts.Silo)
	Sac       func(silo *cmpnts.Silo)
}

func NewSystem(opt ActorSystemOptions) *ActorSystem {
	as := &ActorSystem{}
	sp := func() *ActorSystem { return as }
	as.addr = opt.Addr
	as.logConfig = opt.LogConfig
	as.userSpawn = newSpawn(opt.Addr, addresses.USER, sp, opt.Uac)
	as.systSpawn = newSpawn(opt.Addr, addresses.SYST, sp, opt.Sac)
	as.remoteBreed = newBreed(sp)
	as.depend = depends.NewDepend()
	as.cached = depends.NewCached()
	as.silo = cmpnts.NewConcurrentSilo(func() any {
		return as
	})

	as.invoks, _ = as.silo.AddComponentT(func() *Invoks {
		return &Invoks{}
	})
	as.responds, _ = as.silo.AddComponentT(func() *Responds {
		return &Responds{}
	})
	return as
}

type ActorSystem struct {
	addr        addresses.Address
	logConfig   *logger.LoggerConfig
	userSpawn   *ActorSpawn
	systSpawn   *ActorSpawn
	remoteBreed *RemoteBreed
	depend      *depends.Depend
	cached      *depends.Cached
	silo        *cmpnts.Silo
	invoks      *Invoks
	responds    *Responds
}

func (as *ActorSystem) CreateLogger() *zerolog.Logger {
	return logger.NewLogger(as.logConfig)
}

func (as *ActorSystem) GetAddress() addresses.Address {
	return as.addr
}

func (as *ActorSystem) GetUserSpawn() *ActorSpawn {
	return as.userSpawn
}

func (as *ActorSystem) GetSystSpawn() *ActorSpawn {
	return as.systSpawn
}

func (as *ActorSystem) GetRemoteBreed() *RemoteBreed {
	return as.remoteBreed
}

func (as *ActorSystem) GetInvoks() *Invoks {
	return as.invoks
}

func (as *ActorSystem) GetResponds() *Responds {
	return as.responds
}

func (as *ActorSystem) GetDepend() *depends.Depend {
	return as.depend
}

func (as *ActorSystem) GetCached() *depends.Cached {
	return as.cached
}

func (as *ActorSystem) Stop() {
	as.invoks.Stop()
	as.responds.Stop()
	as.userSpawn.Clear()
	as.systSpawn.Clear()
}
