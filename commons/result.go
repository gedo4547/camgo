package commons

func NewResultVal[T any](value T) OpResult[T] {
	return NewResult(value, nil)
}
func NewResultErr[T any](err error) OpResult[T] {
	var z T
	return NewResult(z, err)
}

func NewResult[T any](value T, err error) OpResult[T] {
	return OpResult[T]{
		value: value,
		err:   err,
	}
}

type OpResult[T any] struct {
	value T
	err   error
}

func (o OpResult[T]) GetError() error {
	return o.err
}

func (o OpResult[T]) GetValue() T {
	return o.value
}
