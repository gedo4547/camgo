package message

import (
	"camgo/agreements"
)

var (
	Tell *agreements.AgreementTell[*TellData]                  = agreements.NewAgreementTell[*TellData]()
	Call *agreements.AgreementCall[*CallDataReq, *CallDataRes] = agreements.NewAgreementCall[*CallDataReq, *CallDataRes]()
)
