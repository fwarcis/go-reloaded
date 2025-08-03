package strings_

import "slices"

type Strings struct {
	Elements []string
}

func NewStrings(s ...string) Strings {
	return Strings{Elements: s}
}

func (strs *Strings) Contains(vals ...string) bool {
	for _, e := range vals {
		if slices.Contains(strs.Elements, e) {
			return true
		}
	}

	return false
}
