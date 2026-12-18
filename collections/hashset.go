package collections

import "iter"

func NewHashSet[T comparable]() *HashSet[T] {
	return &HashSet[T]{
		dic: NewDictionary[T, uint8](),
	}
}

type HashSet[T comparable] struct {
	dic *Dictionary[T, uint8]
}

// IsEmpty implements [Set].
func (h *HashSet[T]) IsEmpty() bool {
	return h.dic.IsEmpty()
}

// TryAdd implements [Set].
func (h *HashSet[T]) TryAdd(item T) bool {
	return h.dic.TryAdd(item, 0)
}

// Contains implements [Set].
func (h *HashSet[T]) Contains(item T) bool {
	_, ok := h.dic.TryGetValue(item)
	return ok
}

// TryRemove implements [Set].
func (h *HashSet[T]) TryRemove(item T) bool {
	_, ok := h.dic.TryRemove(item)
	return ok
}

// All implements [Set].
func (h *HashSet[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for k := range h.dic.All() {
			if !yield(k) {
				return // 支持 break/return 提前退出
			}
		}
	}
}

// Clear implements [Set].
func (h *HashSet[T]) Clear() {
	h.dic.Clear()
}
