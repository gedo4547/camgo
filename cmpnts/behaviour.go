package cmpnts

type Startable interface {
	Start(args any)
}

type Stoppable interface {
	Stop(args any)
}
