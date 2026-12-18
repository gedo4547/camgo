package mails

import (
	"github.com/gedo4547/camgo/addresses"
	"github.com/gedo4547/camgo/commons"
)

func NewEnvelope(id commons.SuId, instr Instr, startpoint addresses.PID, endpoint addresses.PID, timeoutms uint32) Envelope {
	return Envelope{
		id:         id,
		instr:      instr,
		startpoint: startpoint,
		endpoint:   endpoint,
		timeoutms:  timeoutms,
	}
}

type Envelope struct {
	id         commons.SuId
	instr      Instr
	startpoint addresses.PID
	endpoint   addresses.PID
	timeoutms  uint32
}

func (e Envelope) GetId() commons.SuId {
	return e.id
}

func (e Envelope) GetInstr() Instr {
	return e.instr
}

func (e Envelope) GetStartpoint() addresses.PID {
	return e.startpoint
}

func (e Envelope) GetEndpoint() addresses.PID {
	return e.endpoint
}

func (e Envelope) GetTimeoutms() uint32 {
	return e.timeoutms
}
