package mails

import (
	"strings"

	"github.com/gedo4547/camgo/protos"
)

func NewInstrT1[TReq any]() Instr {
	reqFullName, reqProtoable := protos.Descriptor.GetTypeFullName[TReq]()
	return NewInstr(reqFullName, "", reqProtoable)
}

func NewInstrT2[TReq any, TRes any]() Instr {
	reqFullName, reqProtoable := protos.Descriptor.GetTypeFullName[TReq]()
	resFullName, resProtoable := protos.Descriptor.GetTypeFullName[TRes]()
	return NewInstr(reqFullName, resFullName, (reqProtoable && resProtoable))
}

func NewInstr(reqFullName string, resFullName string, remoter bool) Instr {
	return Instr{
		reqfullName: reqFullName,
		resfullName: resFullName,
		remoter:     remoter,
	}
}

type Instr struct {
	reqfullName string
	resfullName string
	remoter     bool
}

func (i Instr) GetReqfullName() string {
	return i.reqfullName
}

func (i Instr) GetResfullName() string {
	return i.resfullName
}

func (i Instr) GetRemoter() bool {
	return i.remoter
}

func (i Instr) String() string {
	var sb strings.Builder
	sb.WriteString(i.reqfullName)
	sb.WriteString("-")
	sb.WriteString(i.resfullName)
	sb.WriteString("=")
	if i.remoter {
		sb.WriteString("true")
	} else {
		sb.WriteString("false")
	}
	return sb.String()
}
