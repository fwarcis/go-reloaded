package lexis

import (
	"unicode"
)

func isStopRune(r rune) bool {
	return unicode.IsSpace(r) || _PUNCTS.Contains(string(r))
}

func ends(i int, runes []rune) bool {
	return i == len(runes)-1
}

func validKind(mod Modifier) bool {
	return _KINDS.Contains(mod.Kind)
}
