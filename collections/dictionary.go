package collections

import "iter"

func NewDictionary[TKey comparable, TValue any]() *Dictionary[TKey, TValue] {
	return &Dictionary[TKey, TValue]{
		dic: make(map[TKey]TValue),
	}
}

type Dictionary[TKey comparable, TValue any] struct {
	dic map[TKey]TValue
}

func (d *Dictionary[TKey, TValue]) Keys() iter.Seq[TKey] {
	return func(yield func(TKey) bool) {
		for k := range d.All() {
			if !yield(k) {
				return
			}
		}
	}
}

// All implements [Dict].
func (d *Dictionary[TKey, TValue]) All() iter.Seq2[TKey, TValue] {
	return func(yield func(TKey, TValue) bool) {
		for k, v := range d.dic {
			if !yield(k, v) {
				return // 支持 break/return 提前退出
			}
		}
	}
}

// IsEmpty implements [Dict].
func (d *Dictionary[TKey, TValue]) IsEmpty() bool {
	return len(d.dic) < 1
}

// TryAdd implements [Dict].
func (d *Dictionary[TKey, TValue]) TryAdd(key TKey, value TValue) bool {
	if _, exists := d.dic[key]; exists {
		return false
	}
	d.dic[key] = value
	return true
}

// TryGetValue implements [Dict].
func (d *Dictionary[TKey, TValue]) TryGetValue(key TKey) (value TValue, ok bool) {
	if value, exists := d.dic[key]; exists {
		return value, true
	}
	return value, false
}

// TryRemove implements [Dict].
func (d *Dictionary[TKey, TValue]) TryRemove(key TKey) (value TValue, ok bool) {
	if value, exists := d.dic[key]; exists {
		delete(d.dic, key)
		return value, true
	}
	return value, false
}

// Clear implements [Dict].
func (d *Dictionary[TKey, TValue]) Clear() {
	clear(d.dic)
}
