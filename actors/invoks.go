package actors

import (
	"errors"

	"github.com/gedo4547/camgo/addresses"
	"github.com/gedo4547/camgo/cmpnts"
	"github.com/gedo4547/camgo/commons"
	"github.com/gedo4547/camgo/io"
	"github.com/gedo4547/camgo/mails"
)

type Invoks struct {
	ft *cmpnts.Feature
}

// Awake implements [cmpnts.Component].
func (ivk *Invoks) Awake(ft *cmpnts.Feature) {
	ivk.ft = ft
}

func (ivk *Invoks) getSystem() *ActorSystem {
	as, ok := ivk.ft.GetCarrierT[*ActorSystem]()
	if ok {
		return as
	}
	return nil
}

func (ivk *Invoks) Call(envelope mails.Envelope, message any, fn func(result commons.OpResult[any])) error {
	if !ivk.getSystem().GetResponds().RegisterRespondKeeper(envelope.GetId(), envelope.GetStartpoint(), envelope.GetTimeoutms(), fn) {
		return errors.New("The same mail address has already been registered.")
	}
	if err := ivk.Tell(envelope, message); err != nil {
		ivk.getSystem().GetResponds().UnregisterRespondKeeper(envelope.GetId())
		return err
	}
	return nil
}

func (ivk *Invoks) Tell(envelope mails.Envelope, message any) error {
	envelope = ivk.checkoutEnvelope(envelope)
	actor, e := ivk.getSuitedActor(envelope.GetEndpoint())
	if e != nil {
		return e
	}
	if actor == nil {
		return errors.New("The endpoint is nil.")
	}
	mail := mails.NewMail(envelope, message)
	return ivk.Send(actor, mail)
}

func (ivk *Invoks) Send(sender io.Writer, item any) error {
	if sender == nil {
		return errors.New("The endpoint is nil.")
	}

	if !sender.Write(item) {
		return errors.New("The endpoint has stopped.")
	}
	return nil
}

func (ivk *Invoks) getSuitedActor(endpoint addresses.PID) (*Actoress, error) {
	if endpoint.GetAddress() != ivk.getSystem().GetAddress() {
		return ivk.getSystem().GetRemoteBreed().GetActor(endpoint.GetAddress())
	}
	if endpoint.GetKind() == addresses.SYST {
		return ivk.getSystem().GetSystSpawn().GetActor(endpoint.GetName())
	}
	return ivk.getSystem().GetUserSpawn().GetActor(endpoint.GetName())
}

func (ivk *Invoks) checkoutEnvelope(envelope mails.Envelope) mails.Envelope {
	b1, startpoint := ivk.checkoutPid(envelope.GetStartpoint())
	b2, endpoint := ivk.checkoutPid(envelope.GetEndpoint())
	if b1 || b2 {
		return mails.NewEnvelope(envelope.GetId(), envelope.GetInstr(), startpoint, endpoint, envelope.GetTimeoutms())
	}
	return envelope
}

func (ivk *Invoks) checkoutPid(pid addresses.PID) (bool, addresses.PID) {
	cluster := pid.GetAddress()
	if cluster == addresses.LocalAddress || cluster == addresses.EmptyAddress {
		return true, addresses.NewPID(ivk.getSystem().GetAddress(), pid.GetKind(), pid.GetName())
	}
	return false, pid
}

func (ivk *Invoks) Stop() {

}
