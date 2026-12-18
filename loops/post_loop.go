package loops

func NewPostLoop(size uint32, rcvfn func(o any), drnfn func(o any)) *PostLoop {
	loop := &PostLoop{
		channel: make(chan any, size),
		done:    make(chan struct{}),
		rcvfn:   rcvfn,
		drnfn:   drnfn,
	}
	loop.run()
	return loop
}

type PostLoop struct {
	channel chan any
	done    chan struct{}
	rcvfn   func(o any)
	drnfn   func(o any)
}

func (l *PostLoop) run() {
	go func() {
		for {
			select {
			case msg := <-l.channel:
				l.rcvfn(msg)
			case <-l.done:
				for {
					select {
					case t := <-l.channel:
						l.drnfn(t)
					default:
						return
					}
				}
			}
		}
	}()
}

func (l *PostLoop) GetCount() uint32 {
	return uint32(len(l.channel))
}

func (l *PostLoop) Write(item any) bool {
	select {
	case <-l.done:
		return false
	case l.channel <- item:
		return true
	}
}

func (l *PostLoop) Stop() {
	close(l.done)
}
