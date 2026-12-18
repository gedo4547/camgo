package remote

func NewServerOptions(bindPort int32) GrpcServerOptions {
	return GrpcServerOptions{
		bindPort: bindPort,
	}
}

type GrpcServerOptions struct {
	bindPort int32
}
