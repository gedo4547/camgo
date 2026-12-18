package support

import (
	"errors"

	"github.com/gedo4547/camgo/actors"
	"github.com/gedo4547/camgo/addresses"
	"github.com/gedo4547/camgo/cmpnts"
	"github.com/gedo4547/camgo/commons"
	"github.com/gedo4547/camgo/mails"
)

type OutputCallResponseDelegate func(result commons.OpResult[any])

type Output struct {
	ft *cmpnts.Feature
}

func (output *Output) Awake(ft *cmpnts.Feature) {
	output.ft = ft
}

func (output *Output) Tell(instr mails.Instr, endpoint addresses.PID, message any) error {
	actor, b := output.ft.GetCarrierT[*actors.Actoress]()
	if !b {
		return errors.New("Invalid operation, not of actor type")
	}
	uid := commons.NewSuId()
	envelope := mails.NewEnvelope(uid, instr, actor.GetPID(), endpoint, 0)

	system := actor.GetSystem()
	return system.GetInvoks().Tell(envelope, message)
}

func (output *Output) Call(instr mails.Instr, endpoint addresses.PID, message any, timeoutms uint32, fn OutputCallResponseDelegate) error {
	actor, b := output.ft.GetCarrierT[*actors.Actoress]()
	if !b {
		return errors.New("Invalid operation, not of actor type")
	}
	uid := commons.NewSuId()
	envelope := mails.NewEnvelope(uid, instr, actor.GetPID(), endpoint, timeoutms)
	return actor.GetSystem().GetInvoks().Call(envelope, message, fn)
}

func (output *Output) Respond(mail *mails.Mail, message any) error {
	envelope := mail.GetEnvelope()
	if envelope.GetInstr().GetResfullName() == "" {
		return errors.New("Invalid mail")
	}
	actor, b := output.ft.GetCarrierT[*actors.Actoress]()
	if !b {
		return errors.New("Invalid operation, not of actor type")
	}
	return actor.GetSystem().GetResponds().Respond(envelope.GetId(), message)
}
