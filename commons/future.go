package commons

import (
	"errors"
	"sync"
)

var cancelledError = errors.New("future cancelled")

type Future[T any] struct {
	once   sync.Once
	value  T
	err    error
	doneCh chan struct{}
}

func NewFuture[T any]() *Future[T] {
	return &Future[T]{
		doneCh: make(chan struct{}),
	}
}

func (f *Future[T]) SetResult(v T) {
	f.once.Do(func() {
		f.value = v
		close(f.doneCh)
	})
}

func (f *Future[T]) SetError(err error) {
	if err == nil {
		err = errors.New("unknown error")
	}
	f.once.Do(func() {
		f.err = err
		close(f.doneCh)
	})
}

func (f *Future[T]) Cancel() {
	f.SetError(cancelledError)
}

func (f *Future[T]) Await() (T, error) {
	<-f.doneCh
	return f.value, f.err
}

func (f *Future[T]) IsDone() bool {
	select {
	case <-f.doneCh:
		return true
	default:
		return false
	}
}
