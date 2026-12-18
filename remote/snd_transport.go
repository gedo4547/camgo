package remote

import (
	"github.com/gedo4547/camgo/actors"
	"github.com/gedo4547/camgo/addresses"
	"github.com/gedo4547/camgo/mails"
	"github.com/gedo4547/camgo/protos"

	"errors"

	"github.com/gedo4547/camgo/utility"

	"github.com/rs/zerolog"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/reflect/protoreflect"
)

func sndMessage(addr addresses.Address, mail *mails.Mail, client *GrpcClient, system *actors.ActorSystem, disfn func(addresses.Address), logger *zerolog.Logger) {
	envelope := mail.GetEnvelope()
	request := mail.GetMessage()
	if !envelope.GetInstr().GetRemoter() {
		if envelope.GetInstr().GetResfullName() != "" {
			err := errors.New("The remote call must be of the protobuf type.")
			system.GetResponds().Respond(envelope.GetId(), err)
		} else {
			if logger.Error().Enabled() {
				logger.Error().Msg("The remote call must be of the protobuf type. startpoint:" + envelope.GetStartpoint().String() + " endproint:" + envelope.GetEndpoint().String())
			}
		}
		return
	}
	v1, _ := request.(protoreflect.ProtoMessage)
	response, err := client.Ask(envelope, v1)
	if err != nil {
		if s, ok := status.FromError(err); ok {
			if s.Code() == codes.Unavailable {
				// 服务不可用，可考虑重试
				disfn(addr)
			} else {
				respond(system, envelope, err)
			}
		}
	} else {
		if val, ok := response.(*protos.PError); ok {
			if !respond(system, envelope, utility.ToError(val)) {

			}
		} else {
			respond(system, envelope, response)
		}
	}
}

func respond(system *actors.ActorSystem, envelope mails.Envelope, response any) bool {
	if envelope.GetInstr().GetResfullName() != "" {
		system.GetResponds().Respond(envelope.GetId(), response)
		return true
	}
	return false
}
