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
	for i := 0; i < len(coll.Elements); {
		deletedInIter := false

		for _, v := range vs {
			if coll.Elements[i] == v {
				coll.Elements = slices.Concat(coll.Elements[:i], coll.Elements[i+1:])
				deletedInIter = true
			}
		}

		if !deletedInIter {
			i++
		}
	}
}

func (coll *Collection[T]) Reverse() {
	for i := 0; i < len(coll.Elements)/2; i++ {
		buf := coll.Elements[len(coll.Elements)-1-i]
		coll.Elements[len(coll.Elements)-1-i] = coll.Elements[i]
		coll.Elements[i] = buf
	}
}
