package remote

import (
	"github.com/gedo4547/camgo/actors"
	"github.com/gedo4547/camgo/addresses"
	"github.com/gedo4547/camgo/cmpnts"
	"github.com/gedo4547/camgo/mails"

	"github.com/rs/zerolog"
)

func NewRemoteor(addr addresses.Address, client *GrpcClient, disfn func(addresses.Address)) *Remoteor {
	return &Remoteor{
		addr:   addr,
		client: client,
		disfn:  disfn,
	}
}

type Remoteor struct {
	addr   addresses.Address
	disfn  func(addresses.Address)
	client *GrpcClient
	actor  *actors.Actoress
	logger *zerolog.Logger
}

func (r *Remoteor) GetConnectedEndpoint() string {
	return r.client.conn.Target()
}

func (r *Remoteor) Awake(ft *cmpnts.Feature) {
	r.actor, _ = ft.GetCarrierT[*actors.Actoress]()
}

func (r *Remoteor) Start(args any) {
	r.logger = r.actor.GetSystem().CreateLogger()
	r.actor.GetRcvChannel().AddPipeline(r.RcvMessage)
}

func (r *Remoteor) RcvMessage(item any) bool {
	if mail, ok := item.(*mails.Mail); ok {
		sndMessage(r.addr, mail, r.client, r.actor.GetSystem(), r.disfn, r.logger)
		return true
	}
	return false
}

func (r *Remoteor) Stop(args any) {
	if r.client != nil {
		r.client.Stop()
	}
}
