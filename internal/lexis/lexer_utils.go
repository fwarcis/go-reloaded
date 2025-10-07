package lexis

import (
	"strings"
	"unicode"

	"go-reloaded/pkg/collections"
)

func isStopRune(r rune) bool {
	return unicode.IsSpace(r) || _PUNCTS.Contains(string(r))
}

func isValidKind(kind string) bool {
	return _MODS.Contains(kind)
}

func ContainsInAnyForm(contents collections.Collection[string], content string) bool {
	return contents.Contains(strings.ToLower(content))
}
