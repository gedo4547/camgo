package collections

import "iter"

// List 是一个表示可变大小数组的序列容器。
type List[T any] struct {
	data []T
}

// NewList 创建一个空的 List 对象。
func NewList[T any]() *List[T] {
	return &List[T]{
		data: []T{},
	}
}

// NewListCap 创建一个具有指定容量的空 List 对象。
func NewListCap[T any](c int) *List[T] {
	return &List[T]{
		data: make([]T, 0, c),
	}
}

// NewListOf 创建一个包含初始值的 List 对象。
func NewListOf[T any](v ...T) *List[T] {
	return &List[T]{
		data: v,
	}
}

// IsEmpty 实现 Container 接口。
func (v *List[T]) IsEmpty() bool {
	return len(v.data) == 0
}

// Len 实现 Container 接口。
func (v *List[T]) Len() int {
	return len(v.data)
}

// Cap 返回向量的容量。
func (v *List[T]) Cap() int {
	return cap(v.data)
}

// Clear 擦除向量中的所有元素。调用后，Len() 返回零。
// 保持向量的 Cap() 不变。
func (v *List[T]) Clear() {
	v.data = v.data[0:0]
}

// Reserve 增加向量的容量（向量在不需要重新分配的情况下可以容纳的元素总数），
// 使其大于或等于 l。如果 l 大于当前的 Cap()，则分配新存储空间，否则函数不执行任何操作。
// Reserve() 不改变向量的大小。
func (v *List[T]) Reserve(l int) {
	if cap(v.data) < l {
		t := make([]T, len(v.data), l)
		copy(t, v.data)
		v.data = t
	}
}

// Shrink 移除向量中未使用的容量。
func (v *List[T]) Shrink() {
	if cap(v.data) > len(v.data) {
		v.data = append([]T{}, v.data...)
	}
}

// At 返回索引 i 处的元素值。
// 你也可以使用 [] 运算符，但那个更好（指直接操作底层切片时）。
func (v *List[T]) At(i int) T {
	return v.data[i]
}

// Set 设置索引 i 处元素的值。
// 你也可以使用 [] 运算符，但那个更好。
func (v *List[T]) Set(i int, x T) {
	v.data[i] = x
}

// PushBack 将一个元素推送到向量的末尾。
func (v *List[T]) PushBack(x T) {
	v.data = append(v.data, x)
}

// Add 将值 x... 追加到向量的尾部。
func (v *List[T]) Add(x ...T) {
	v.data = append(v.data, x...)
}

// Insert 将值 x... 插入到向量的索引 i 处。
// 插入后，(*v)[i] == x[0]。
// 如果 i 超出范围，Insert 会 panic。
//
// 复杂度: O(len(s) + len(v))。
func (v *List[T]) Insert(i int, x ...T) {
	s := v.data
	total := len(s) + len(x)
	if total <= cap(s) {
		s2 := s[:total]
		copy(s2[i+len(x):], s[i:])
		copy(s2[i:], x)
		v.data = s2
		return
	}
	s2 := make([]T, total)
	copy(s2, s[:i])
	copy(s2[i:], x)
	copy(s2[i+len(x):], s[i:])
	v.data = s2
}

// Remove 移除向量中的 1 个元素。
//
// 复杂度: O(len(s) - i)。
func (v *List[T]) Remove(i int) {
	v.RemoveRange(i, i+1)
}

// RemoveRange 移除向量中范围 [i, j) 内的元素。
func (v *List[T]) RemoveRange(i, j int) {
	v.data = append(v.data[:i], v.data[j:]...)
}

// RemoveLength 移除向量中范围 [i, i+len) 内的元素。
func (v *List[T]) RemoveLength(i int, length int) {
	v.RemoveRange(i, i+length)
}

// All 返回一个迭代器，支持在 for-range 循环中遍历列表中的所有元素。
// 使用示例：
// for index, value := range myList.All() {
//     fmt.Println(index, value)
// }
func (v *List[T]) All() iter.Seq2[int, T] {
	return func(yield func(int, T) bool) {
		for i, val := range v.data {
			if !yield(i, val) {
				return
			}
		}
	}
}

// AllValues 返回一个仅包含值的迭代器，适用于只关心元素不关心索引的场景。
// 使用示例：
// for value := range myList.AllValues() {
//     fmt.Println(value)
// }
func (v *List[T]) AllValues() iter.Seq[T] {
	return func(yield func(T) bool) {
		for _, val := range v.data {
			if !yield(val) {
				return
			}
		}
	}
}

func (v *List[T]) ToArray() []T {
	arr := make([]T, len(v.data))
	copy(arr, v.data)
	return arr
}
