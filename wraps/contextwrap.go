package wraps

import (
	"errors"

	"github.com/gedo4547/camgo/commons"
	"github.com/gedo4547/camgo/mails"
	"github.com/gedo4547/camgo/support"
)

func NewTelltext[TMessage any](mail *mails.Mail) Telltextwrap[TMessage] {
	return Telltextwrap[TMessage]{
		mail: mail,
	}
}

func NewCalltext[TRequest any, TResponse any](mail *mails.Mail, output *support.Output) Calltextwrap[TRequest, TResponse] {
	return Calltextwrap[TRequest, TResponse]{
		mail:   mail,
		output: output,
	}
}

type Telltextwrap[TMessage any] struct {
	mail *mails.Mail
}

func (c Telltextwrap[TMessage]) GetMessage() commons.OpResult[TMessage] {
	if me, ok := c.mail.GetMessage().(error); ok {
		return commons.NewResultErr[TMessage](me)
	}

	if mv, ok := c.mail.GetMessage().(TMessage); ok {
		return commons.NewResultVal(mv)
	}

	return commons.NewResultErr[TMessage](errors.New("Types of accidents"))
}

type Calltextwrap[TRequest any, TResponse any] struct {
	mail   *mails.Mail
	output *support.Output
}

func (c Calltextwrap[TRequest, TResponse]) GetMessage() commons.OpResult[TRequest] {
	if mv, ok := c.mail.GetMessage().(TRequest); ok {
		return commons.NewResultVal(mv)
	}

	if me, ok := c.mail.GetMessage().(error); ok {
		return commons.NewResultErr[TRequest](me)
	}

	return commons.NewResultErr[TRequest](errors.New("Types of accidents"))
}

func (c Calltextwrap[TRequest, TResponse]) RespondVal(response TResponse) error {
	return c.output.Respond(c.mail, response)
}

func (c Calltextwrap[TRequest, TResponse]) RespondErr(err error) error {
	return c.output.Respond(c.mail, err)
}
