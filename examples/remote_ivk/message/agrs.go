package message

import (
	"github.com/gedo4547/camgo/agreements"
)

var (
	Tell *agreements.AgreementTell[*TellData]                  = agreements.NewAgreementTell[*TellData]()
	Call *agreements.AgreementCall[*CallDataReq, *CallDataRes] = agreements.NewAgreementCall[*CallDataReq, *CallDataRes]()
)
