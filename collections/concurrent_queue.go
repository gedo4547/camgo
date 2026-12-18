package collections

import (
	"github.com/puzpuzpuz/xsync/v4"
)

func NewConcurrentQueue[T comparable](capacity int) *ConcurrentQueue[T] {
	return &ConcurrentQueue[T]{
		que: xsync.NewMPMCQueue[T](capacity),
	}
}

type ConcurrentQueue[T comparable] struct {
	que *xsync.MPMCQueue[T]
}

// TryEnqueue implements [Que].
func (c *ConcurrentQueue[T]) TryEnqueue(item T) bool {
	return c.que.TryEnqueue(item)
}

// TryDequeue implements [Que].
func (c *ConcurrentQueue[T]) TryDequeue() (item T, ok bool) {
	return c.que.TryDequeue()
}

// Clear implements [Que].
func (c *ConcurrentQueue[T]) Clear() {
	for {
		if _, ok := c.que.TryDequeue(); !ok {
			break
		}
	}
}
