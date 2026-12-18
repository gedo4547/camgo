package collections

import "iter"

type ReadonlyDict[TKey comparable, TValue any] interface {
	IsEmpty() bool
	Keys() iter.Seq[TKey]
	All() iter.Seq2[TKey, TValue]
	TryGetValue(key TKey) (value TValue, ok bool)
}

type Dict[TKey comparable, TValue any] interface {
	ReadonlyDict[TKey, TValue]
	TryAdd(key TKey, value TValue) bool
	TryRemove(key TKey) (value TValue, ok bool)
	Clear()
}
