package collections

import (
	"iter"

	"github.com/puzpuzpuz/xsync/v4"
)

func NewConcurrentDictionary[TKey comparable, TValue any]() *ConcurrentDictionary[TKey, TValue] {
	return &ConcurrentDictionary[TKey, TValue]{
		dic: xsync.NewMap[TKey, TValue](),
	}
}

type ConcurrentDictionary[TKey comparable, TValue any] struct {
	dic *xsync.Map[TKey, TValue]
}

func (c *ConcurrentDictionary[TKey, TValue]) IsEmpty() bool {
	hasValue := false
	c.dic.Range(func(key TKey, value TValue) bool {
		hasValue = true
		return false
	})
	return !hasValue
}

func (c *ConcurrentDictionary[TKey, TValue]) Keys() iter.Seq[TKey] {
	return func(yield func(TKey) bool) {
		for k := range c.All() {
			if !yield(k) {
				return
			}
		}
	}
}

func (c *ConcurrentDictionary[TKey, TValue]) All() iter.Seq2[TKey, TValue] {
	return c.dic.Range
}

func (c *ConcurrentDictionary[TKey, TValue]) TryAdd(key TKey, value TValue) bool {
	_, loaded := c.dic.LoadOrStore(key, value)
	return !loaded
}

func (c *ConcurrentDictionary[TKey, TValue]) TryGetValue(key TKey) (value TValue, ok bool) {
	return c.dic.Load(key)
}

func (c *ConcurrentDictionary[TKey, TValue]) TryRemove(key TKey) (value TValue, ok bool) {
	return c.dic.LoadAndDelete(key)
}

func (c *ConcurrentDictionary[TKey, TValue]) Clear() {
	c.dic.Clear()
}
