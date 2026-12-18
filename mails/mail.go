package mails

func NewMail(envelope Envelope, message any) *Mail {
	return &Mail{
		envelope: envelope,
		message:  message,
	}
}

type Mail struct {
	envelope Envelope
	message  any
}

func (m *Mail) GetEnvelope() Envelope {
	return m.envelope
}

func (m *Mail) GetMessage() any {
	return m.message
}
