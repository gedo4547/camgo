package support

import (
	"errors"

	"github.com/gedo4547/camgo/actors"
	"github.com/gedo4547/camgo/cmpnts"
	"github.com/gedo4547/camgo/collections"
	"github.com/gedo4547/camgo/mails"
)

type InputRequestDelegate func(mail *mails.Mail)

type Input struct {
	ft      *cmpnts.Feature
	output  *Output
	tellDic collections.Dict[mails.Instr, func(mail *mails.Mail) bool]
	callDic collections.Dict[mails.Instr, func(mail *mails.Mail) bool]
}

func (input *Input) Awake(ft *cmpnts.Feature) {
	input.ft = ft
	input.tellDic = collections.NewDictionary[mails.Instr, func(mail *mails.Mail) bool]()
	input.callDic = collections.NewDictionary[mails.Instr, func(mail *mails.Mail) bool]()
	a, ok := input.ft.GetCarrierT[*actors.Actoress]()
	if ok {
		input.output, _ = a.GetSilo().GetCarrierT[*Output]()
		a.GetRcvChannel().AddPipeline(input.rcvChannelListener)
		a.GetDrnChannel().AddPipeline(input.drnChannelListener)
	}
}

func (input *Input) drnChannelListener(o any) bool {
	switch v := o.(type) {
	case *mails.Mail:
		if v.GetEnvelope().GetInstr().GetResfullName() != "" {
			input.output.Respond(v, errors.New("The target has stopped operating."))
		}
		return true
	}
	return false
}

func (input *Input) rcvChannelListener(o any) bool {
	switch v := o.(type) {
	case func():
		v()
		return true
	case *mails.Mail:
		if v.GetEnvelope().GetInstr().GetResfullName() != "" {
			input.receiveCall(v)
		} else {
			input.receiveTell(v)
		}
		return true
	}
	return false
}

func (input *Input) TellListener[TRequest any](instr mails.Instr, fn InputRequestDelegate) error {
	if input.addListener[TRequest](instr, input.tellDic, fn) {
		return errors.New("Registered Tell listener instr:" + instr.String())
	}
	return nil
}

func (input *Input) CallListener[TRequest any, TResponse any](instr mails.Instr, fn InputRequestDelegate) error {
	if input.addListener[TRequest](instr, input.callDic, fn) {
		return errors.New("Registered Call listener instr:" + instr.String())
	}
	return nil
}

func (input *Input) addListener[TMessage any](instr mails.Instr, dic collections.Dict[mails.Instr, func(mail *mails.Mail) bool], fn InputRequestDelegate) bool {
	linstener := func(mail *mails.Mail) bool {
		if _, ok := mail.GetMessage().(TMessage); ok {
			fn(mail)
			return true
		}
		return false
	}
	return dic.TryAdd(instr, linstener)
}

func (input *Input) receiveTell(mail *mails.Mail) {
	if fn, ok := input.tellDic.TryGetValue(mail.GetEnvelope().GetInstr()); ok {
		fn(mail)
	}
}

func (input *Input) receiveCall(mail *mails.Mail) {
	if fn, ok := input.callDic.TryGetValue(mail.GetEnvelope().GetInstr()); ok {
		fn(mail)
	} else {
		input.output.Respond(mail, errors.New("The call failed. The target did not register the corresponding listener."))
	}
}
