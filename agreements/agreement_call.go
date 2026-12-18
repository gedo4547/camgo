package agreements

import (
	"errors"

	"github.com/gedo4547/camgo/addresses"
	"github.com/gedo4547/camgo/classprns"
	"github.com/gedo4547/camgo/commons"
	"github.com/gedo4547/camgo/mails"
	"github.com/gedo4547/camgo/wraps"
)

func NewAgreementCall[TRequest any, TResponse any]() *AgreementCall[TRequest, TResponse] {
	return &AgreementCall[TRequest, TResponse]{
		instr: classprns.NewClassprn(func() (mails.Instr, error) {
			return mails.NewInstrT2[TRequest, TResponse](), nil
		}),
	}
}

type AgreementCallRequestDelegate[TRequest any, TResponse any] func(context wraps.Calltextwrap[TRequest, TResponse])
type AgreementCallResponseDelegate[TResponse any] func(result commons.OpResult[TResponse])

type AgreementCall[TRequest any, TResponse any] struct {
	instr *classprns.Classprn[mails.Instr]
}

func (ac *AgreementCall[TRequest, TResponse]) Receive(actor *wraps.Actorwrap, fn AgreementCallRequestDelegate[TRequest, TResponse]) error {
	if fn == nil {
		return errors.New("fn is null")
	}

	tfn := func(mail *mails.Mail) {
		ctx := wraps.NewCalltext[TRequest, TResponse](mail, actor.GetOutput())
		fn(ctx)
	}

	return actor.GetInput().CallListener[TRequest, TResponse](ac.instr.GetResult().GetValue(), tfn)
}

func (ac *AgreementCall[TRequest, TResponse]) Call(actor *wraps.Actorwrap, endpoint addresses.PID, request TRequest, timeoutms uint32, fn AgreementCallResponseDelegate[TResponse]) error {
	if fn == nil {
		return errors.New("fn is null")
	}

	tfn := func(result commons.OpResult[any]) {
		if err := result.GetError(); err != nil {
			result0 := commons.NewResultErr[TResponse](err)
			fn(result0)
			return
		}

		if res, ok := result.GetValue().(TResponse); ok {
			result1 := commons.NewResultVal(res)
			fn(result1)
			return
		}

		result3 := commons.NewResultErr[TResponse](errors.New("Types of accidents"))
		fn(result3)
	}

	return actor.GetOutput().Call(ac.instr.GetResult().GetValue(), endpoint, request, timeoutms, tfn)
}
