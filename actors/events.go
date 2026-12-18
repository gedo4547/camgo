package actors

import "camgo/cmpnts"

var (
	stop = &stopEvent{}
)

type startEvent struct {
	fn func(silo *cmpnts.Silo)
}

type stopEvent struct {
}
