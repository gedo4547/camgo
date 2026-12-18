package remote

import (
	"context"
	"errors"

	"github.com/gedo4547/camgo/actors"
	"github.com/gedo4547/camgo/commons"
	"github.com/gedo4547/camgo/mails"
	"github.com/gedo4547/camgo/protos"
	"github.com/gedo4547/camgo/utility"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
)

func rcvMessage(ctx context.Context, req *protos.PRequest, system *actors.ActorSystem) (*protos.PResponse, error) {
	pEnvelope := req.GetEnvelope()
	envelope := utility.ToEnvelope(pEnvelope)

	mt, err := protoregistry.GlobalTypes.FindMessageByName(protoreflect.FullName(pEnvelope.GetInstr().GetReqfullName()))
	if err != nil {
		println("服务器 protoregistry.GlobalTypes.FindMessageByName 失败。err:", err.Error(), "name:", pEnvelope.GetInstr().GetReqfullName())

		res := newErrResponse(err)
		return res, nil
	}
	msg := mt.New().Interface()
	if err := proto.Unmarshal(req.Package, msg); err != nil {
		res := newErrResponse(err)
		return res, nil
	}

	if req.GetEnvelope().GetInstr().GetResfullName() == "" {
		return rcvTell1(envelope, msg, system)
	} else {
		return rcvCall1(envelope, msg, system)
	}
}

func rcvTell1(envelope mails.Envelope, message protoreflect.ProtoMessage, system *actors.ActorSystem) (*protos.PResponse, error) {
	_ = system.GetInvoks().Tell(envelope, message)
	return &protos.PResponse{}, nil
}

func rcvCall1(envelope mails.Envelope, message protoreflect.ProtoMessage, system *actors.ActorSystem) (*protos.PResponse, error) {
	f := commons.NewFuture[any]()
	err := system.GetInvoks().Call(envelope, message, func(result commons.OpResult[any]) {
		if result.GetError() != nil {
			f.SetError(result.GetError())
		} else {
			f.SetResult(result.GetValue())
		}
	})

	if err != nil {
		f.SetError(err)
	}

	var data any
	pak, err := f.Await()
	if err != nil {
		res := newErrResponse(err)
		return res, nil
	} else {
		data = pak
	}

	v1, ok := data.(proto.Message)
	if !ok {
		res := newErrResponse(errors.New("Incorrect message type"))
		return res, nil
	}

	bytes, err := proto.Marshal(v1)
	if err != nil {
		res := newErrResponse(err)
		return res, nil
	} else {
		res := &protos.PResponse{
			Type:    2,
			Package: bytes,
		}
		return res, nil
	}
}

func newErrResponse(err error) *protos.PResponse {
	e := utility.ToPError(err)
	bytes, _ := proto.Marshal(e)
	return &protos.PResponse{
		Type:    1,
		Package: bytes,
	}
}
