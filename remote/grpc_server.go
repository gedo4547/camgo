package remote

import (
	context "context"
	"log"
	"net"

	"github.com/gedo4547/camgo/actors"
	"github.com/gedo4547/camgo/convert"
	"github.com/gedo4547/camgo/protos"

	grpc "google.golang.org/grpc"
)

func NewServer(system *actors.ActorSystem, opt GrpcServerOptions) *GrpcServer {
	gs := &GrpcServer{}
	gs.system = system
	gs.opt = opt
	gs.receiver = NewGrpcReceiver(gs.rcv)
	return gs
}

type GrpcServer struct {
	system     *actors.ActorSystem
	receiver   *GrpcReceiver
	listener   net.Listener
	grpcServer *grpc.Server
	opt        GrpcServerOptions
}

func (gs *GrpcServer) Start() error {
	lis, err := net.Listen("tcp", ":"+convert.SignedIntegerToStringD10(gs.opt.bindPort))
	if err != nil {
		return err
	}
	server := grpc.NewServer()
	protos.RegisterGRpcServiceServer(server, gs.receiver)
	gs.listener = lis
	gs.grpcServer = server
	go func() {
		if err := server.Serve(lis); err != nil {
			log.Printf("gRPC server exited with error: %v", err)
		}
	}()

	return nil
}

func (gs *GrpcServer) GetBindEndpoint() string {
	return gs.listener.Addr().String()
}

func (gs *GrpcServer) rcv(ctx context.Context, req *protos.PRequest) (*protos.PResponse, error) {
	return rcvMessage(ctx, req, gs.system)
}

func (as *GrpcServer) Stop() {
	if as.grpcServer != nil {
		as.grpcServer.Stop()
		as.grpcServer = nil
	}
}
