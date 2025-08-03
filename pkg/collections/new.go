package collections

type Collection[T comparable] struct {
	Elements []T
}

func NewCollection[T comparable](s ...T) Collection[T] {
	return Collection[T]{Elements: s}
}
