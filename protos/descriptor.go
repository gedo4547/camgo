package protos

import (
	reflect "reflect"

	"github.com/gedo4547/camgo/collections"

	protoreflect "google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
)

func Initialize() {
	Descriptor = newDescriptor()
}

var Descriptor *PBDescriptor

func newDescriptor() *PBDescriptor {
	d := &PBDescriptor{
		dict: collections.NewDictionary[reflect.Type, *PBMessage](),
	}
	protoregistry.GlobalTypes.RangeMessages(func(mt protoreflect.MessageType) bool {
		m := mt.Zero()
		if m == nil {
			return false
		}
		t := reflect.TypeOf(m.Interface())
		for t.Kind() == reflect.Ptr {
			t = t.Elem()
		}

		fullName := m.Interface().ProtoReflect().Descriptor().FullName()
		d.dict.TryAdd(t, &PBMessage{
			fullName: string(fullName),
		})
		return true
	})
	return d
}

type PBMessage struct {
	fullName string
}

type PBDescriptor struct {
	dict *collections.Dictionary[reflect.Type, *PBMessage]
}

func (d *PBDescriptor) GetTypeFullName[T any]() (string, bool) {
	t := reflect.TypeFor[T]()
	if val, ok := d.getFullName(t); ok {
		return val, true
	} else {
		return t.String(), false
	}
}

func (d *PBDescriptor) getFullName(rt reflect.Type) (string, bool) {
	if rt.Kind() == reflect.Ptr {
		rt = rt.Elem()
	}

	if msg, exists := d.dict.TryGetValue(rt); exists {
		return msg.fullName, true
	}
	return "", false
}

/*
protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative protos/cams.proto

protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative examples/remote_ivk/message/*.proto
*/
