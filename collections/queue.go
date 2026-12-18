package collections

type Queue[T comparable] struct {
	items []T
	head  int // 指向队首元素
	tail  int // 指向下一个可写入的位置
	size  int // 当前元素数量
	cap   int // 队列容量
}

// NewQueue 创建一个指定容量的环形队列
func NewQueue[T comparable](capacity int) *Queue[T] {
	return &Queue[T]{
		items: make([]T, capacity),
		cap:   capacity,
	}
}

// TryEnqueue 尝试入队。如果队列已满，返回 false
func (q *Queue[T]) TryEnqueue(item T) bool {
	if q.size == q.cap {
		return false
	}
	q.items[q.tail] = item
	q.tail = (q.tail + 1) % q.cap
	q.size++
	return true
}

// TryDequeue 尝试出队。如果队列为空，返回零值和 false
func (q *Queue[T]) TryDequeue() (item T, ok bool) {
	if q.size == 0 {
		return item, false
	}
	item = q.items[q.head]
	// 重要：清空引用，帮助 GC 回收（特别是 T 为指针或包含指针的结构体时）
	var zero T
	q.items[q.head] = zero

	q.head = (q.head + 1) % q.cap
	q.size--
	return item, true
}

func (q *Queue[T]) Clear() {
	var zero T
	for i := 0; i < q.cap; i++ {
		q.items[i] = zero
	}
	q.head = 0
	q.tail = 0
	q.size = 0
}
