package collections

type Que[T comparable] interface {
	TryEnqueue(item T) bool
	TryDequeue() (item T, ok bool)
	Clear()
}
