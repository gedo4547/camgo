package remote

import (
	context "context"

	"github.com/gedo4547/camgo/protos"
)

func NewGrpcReceiver(fn func(ctx context.Context, req *protos.PRequest) (*protos.PResponse, error)) *GrpcReceiver {
	return &GrpcReceiver{
		fn: fn,
	}
}

type GrpcReceiver struct {
	protos.UnimplementedGRpcServiceServer
	fn func(ctx context.Context, req *protos.PRequest) (*protos.PResponse, error)
}

func (gt *GrpcReceiver) Ask(ctx context.Context, req *protos.PRequest) (*protos.PResponse, error) {
	return gt.fn(ctx, req)
}
