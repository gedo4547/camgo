package actors

import "github.com/gedo4547/camgo/cmpnts"

var (
	stop = &stopEvent{}
)

type startEvent struct {
	fn func(silo *cmpnts.Silo)
}

type stopEvent struct {
}
