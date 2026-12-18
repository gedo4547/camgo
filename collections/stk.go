package collections

import "iter"

type ReadonlyStk[T comparable] interface {
	IsEmpty() bool
	All() iter.Seq[T]
}

type Stk[T comparable] interface {
	ReadonlyStk[T]
}
