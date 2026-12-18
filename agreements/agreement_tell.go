package agreements

import (
	"errors"

	"github.com/gedo4547/camgo/addresses"
	"github.com/gedo4547/camgo/classprns"
	"github.com/gedo4547/camgo/mails"
	"github.com/gedo4547/camgo/wraps"
)

func NewAgreementTell[TRequest any]() *AgreementTell[TRequest] {
	return &AgreementTell[TRequest]{
		instr: classprns.NewClassprn(func() (mails.Instr, error) {
			return mails.NewInstrT1[TRequest](), nil
		}),
	}
}

type AgreementTellDelegate[TRequest any] func(context wraps.Telltextwrap[TRequest])

type AgreementTell[TRequest any] struct {
	instr *classprns.Classprn[mails.Instr]
}

func (at *AgreementTell[TRequest]) Receive(actor *wraps.Actorwrap, fn AgreementTellDelegate[TRequest]) error {
	if fn == nil {
		return errors.New("fn is null")
	}

	tfn := func(mail *mails.Mail) {
		ctx := wraps.NewTelltext[TRequest](mail)
		fn(ctx)
	}

	return actor.GetInput().TellListener[TRequest](at.instr.GetResult().GetValue(), tfn)
}

func (at *AgreementTell[TRequest]) Tell(actor *wraps.Actorwrap, endpoint addresses.PID, message TRequest) error {
	return actor.GetOutput().Tell(at.instr.GetResult().GetValue(), endpoint, message)
}
