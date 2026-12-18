package collections

import "iter"

type ReadonlySet[T comparable] interface {
	IsEmpty() bool
	All() iter.Seq[T]
	Contains(item T) bool
}

type Set[T comparable] interface {
	ReadonlySet[T]
	TryAdd(item T) bool
	TryRemove(item T) bool
	Clear()
}
