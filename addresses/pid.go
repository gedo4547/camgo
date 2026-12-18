package addresses

func NewLocalUserPID(name string) PID {
	return NewUserPID(LocalAddress, name)
}

func NewLocalSystPID(name string) PID {
	return NewSystPID(LocalAddress, name)
}

func NewUserPID(addr Address, name string) PID {
	return NewPID(addr, USER, name)
}

func NewSystPID(addr Address, name string) PID {
	return NewPID(addr, SYST, name)
}

func NewPID(addr Address, kind uint8, name string) PID {
	return PID{
		addr: addr,
		kind: kind,
		name: name,
	}
}

var (
	EmptyPID  = PID{addr: EmptyAddress, kind: 0, name: ""}
	SystemPID = PID{addr: LocalAddress, kind: SYST, name: "system"}
)

const (
	USER = 1
	SYST = 2
)

type PID struct {
	addr Address
	kind uint8
	name string
}

func (u PID) GetAddress() Address {
	return u.addr
}

func (u PID) GetName() string {
	return u.name
}

func (u PID) GetKind() uint8 {
	return u.kind
}

// func (u PID) Equal(other PID) bool {
// 	return u.addr == other.addr && u.name == other.name && u.kind == other.kind
// }

func (u PID) String() string {
	kind := ""
	switch u.kind {
	case SYST:
		kind = "syst"
	case USER:
		kind = "user"
	default:
		kind = "unknown"
	}
	return "actor://" + u.addr.String() + "/" + kind + "/" + u.name
}
