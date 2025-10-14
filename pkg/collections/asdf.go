package collections

import "slices"

func (coll *Collection[T]) Len() int {
	return len(coll.Elements)
}

func (coll *Collection[T]) Contains(vs ...T) bool {
	for _, el := range vs {
		if slices.Contains(coll.Elements, el) {
			return true
		}
	}

	return false
}

func (coll *Collection[T]) Equal(v []T) bool {
	return slices.Equal(coll.Elements, v)
}

func (coll *Collection[T]) Append(elems ...T) {
	coll.Elements = append(coll.Elements, elems...)
}

func (coll *Collection[T]) RemoveAll(elems ...T) {
	for i := 0; i < len(coll.Elements); {
		deletedInIter := false

		for _, v := range elems {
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

func (coll *Collection[T]) Concat(vs ...Collection[T]) Collection[T] {
	res := NewCollection(coll.Elements...)

	for _, collection := range vs {
		for _, el := range collection.Elements {
			res.Append(el)
		}
	}

	return res
}
