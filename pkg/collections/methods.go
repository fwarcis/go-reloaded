package collections

import "slices"

func (coll *Collection[T]) Contains(vs ...T) bool {
	for _, e := range vs {
		if slices.Contains(coll.Elements, e) {
			return true
		}
	}

	return false
}

func (coll *Collection[T]) Equal(v []T) bool {
	return slices.Equal(coll.Elements, v)
}

func (coll *Collection[T]) Append(vs ...T) {
	coll.Elements = append(coll.Elements, vs...)
}

func (coll *Collection[T]) RemoveAll(vs ...T) {
	for i, e := range coll.Elements {
		for _, v := range vs {
			if e == v {
				coll.Elements = slices.Concat(coll.Elements[:i], coll.Elements[i+1:])
			}
		}
	}
}
