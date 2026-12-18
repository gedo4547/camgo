package remote

import (
	context "context"
	"time"

	"github.com/gedo4547/camgo/mails"
	"github.com/gedo4547/camgo/protos"
	"github.com/gedo4547/camgo/utility"

	grpc "google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/proto"
	protoreflect "google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
)

func NewGrpcClient() *GrpcClient {
	return &GrpcClient{}
}

type GrpcClient struct {
	conn   *grpc.ClientConn
	client protos.GRpcServiceClient
}

func (c *GrpcClient) Start(uri string) error {
	// conn, err := grpc.NewClient(uri, grpc.WithTransportCredentials(insecure.NewCredentials()))
	conn, err := grpc.NewClient(uri, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		println("grpc.NewClient 失败。url:", uri)
		return err
	}

	c.conn = conn
	c.client = protos.NewGRpcServiceClient(conn)
	return nil
}

func (c *GrpcClient) Ask(envelope mails.Envelope, request protoreflect.ProtoMessage) (protoreflect.ProtoMessage, error) {
	//rpc调用超时时间+5秒
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(envelope.GetTimeoutms()+5000)*time.Millisecond)
	defer cancel()

	reqPak, err := proto.Marshal(request)
	if err != nil {
		println("11111111111111111111111111111111111111request proto.Marshal 失败。err:", err.Error())
		return nil, err
	}
	resp, err := c.client.Ask(ctx, &protos.PRequest{
		Envelope: utility.ToProtoEnvelope(envelope),
		Package:  reqPak,
	})
	if err != nil {
		println("22222222222222222222222222222222222222c.client.Ask 失败。err:", err.Error(), "instr:", envelope.GetInstr().String())
		return nil, err
	}

	var mt protoreflect.MessageType
	if resp.Type == 1 {
		mt, err = protoregistry.GlobalTypes.FindMessageByName("cams.PError")
	} else {
		mt, err = protoregistry.GlobalTypes.FindMessageByName(protoreflect.FullName(envelope.GetInstr().GetResfullName()))
	}
	if err != nil {
		println("33333333333333333333333333333333333333protoregistry.GlobalTypes.FindMessageByName 失败。err:", err.Error(), "name:", envelope.GetInstr().GetResfullName())
		return nil, err
	}
	msg := mt.New().Interface()
	if err := proto.Unmarshal(resp.Package, msg); err != nil {
		println("44444444444444444444444444444444444444proto.Unmarshal 失败。err:", err.Error())
		return nil, err
	}
	return msg, nil
}

func (c *GrpcClient) Stop() {
	c.conn.Close()
}
