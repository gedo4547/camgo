package utility

import (
	"errors"

	"github.com/gedo4547/camgo/addresses"
	"github.com/gedo4547/camgo/commons"
	"github.com/gedo4547/camgo/mails"
	"github.com/gedo4547/camgo/protos"
)

func ToProtoSuid(id commons.SuId) *protos.PSuId {
	return &protos.PSuId{
		Low:  id.Low,
		High: id.High,
	}
}

func ToProtoAddress(addr addresses.Address) *protos.PAddress {
	return &protos.PAddress{
		ClusterId: addr.GetClusterId(),
		ServiceId: addr.GetServiceId(),
	}
}

func ToProtoPid(pid addresses.PID) *protos.PPID {
	ppid := &protos.PPID{}
	ppid.Cluster = ToProtoAddress(pid.GetAddress())
	ppid.Kind = uint32(pid.GetKind())
	ppid.Name = pid.GetName()
	return ppid
}

func ToProtoInstr(instr mails.Instr) *protos.PInstr {
	return &protos.PInstr{
		ReqfullName: instr.GetReqfullName(),
		ResfullName: instr.GetResfullName(),
		Remoter:     instr.GetRemoter(),
	}
}

func ToProtoEnvelope(envelope mails.Envelope) *protos.PEnvelope {
	pEnvelope := &protos.PEnvelope{}
	pEnvelope.Id = ToProtoSuid(envelope.GetId())
	pEnvelope.Instr = ToProtoInstr(envelope.GetInstr())
	pEnvelope.Startpoint = ToProtoPid(envelope.GetStartpoint())
	pEnvelope.Endpoint = ToProtoPid(envelope.GetEndpoint())
	pEnvelope.Timeoutms = envelope.GetTimeoutms()
	return pEnvelope
}

func ToPError(err error) *protos.PError {
	return &protos.PError{
		Text: err.Error(),
	}
}

func ToSuid(id *protos.PSuId) commons.SuId {
	return commons.SuId{
		Low:  id.Low,
		High: id.High,
	}
}

func ToAddress(addr *protos.PAddress) addresses.Address {
	return addresses.NewAddress(addr.ClusterId, addr.ServiceId)
}

func ToPid(pid *protos.PPID) addresses.PID {
	return addresses.NewPID(ToAddress(pid.GetCluster()), uint8(pid.Kind), pid.GetName())
}

func ToInstr(pinstr *protos.PInstr) mails.Instr {
	return mails.NewInstr(pinstr.ReqfullName, pinstr.ResfullName, pinstr.Remoter)
}

func ToEnvelope(envelope *protos.PEnvelope) mails.Envelope {
	return mails.NewEnvelope(
		ToSuid(envelope.GetId()),
		ToInstr(envelope.GetInstr()),
		ToPid(envelope.GetStartpoint()),
		ToPid(envelope.GetEndpoint()),
		envelope.Timeoutms)
}

func ToError(err *protos.PError) error {
	return errors.New("remote:" + err.Text)
}

/**
protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative remote/cams.proto


*/
