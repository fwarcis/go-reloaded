package lexis

import (
	"unicode"

	"go-reloaded/pkg/strings_"
)

func makeModifier(content string) *Modifier {
	expected := strings_.NewStrings(_LPAREN)
	mod := &Modifier{}

	for _, r := range content {
		if expected.Contains(_LPAREN) && r == '(' {
			expected = strings_.NewStrings(_MOD)
		} else if expected.Contains(_MOD) && r != ',' && r != ')' {
			mod.Kind += string(r)
			expected = strings_.NewStrings(_MOD, _COMMA, _RPAREN)
		} else if expected.Contains(_COMMA) && r == ',' && isValidKind(*mod) {
			expected = strings_.NewStrings(_SPACE)
		} else if expected.Contains(_SPACE) && r == ' ' {
			expected = strings_.NewStrings(_DIGIT)
		} else if expected.Contains(_DIGIT) && unicode.IsDigit(r) {
			digit := int(r - '0')
			mod.ToTurn = mod.ToTurn*10 + digit
			expected = strings_.NewStrings(_DIGIT, _RPAREN)
		} else if expected.Contains(_RPAREN) && expected.Contains(_DIGIT) && r == ')' && isValidKind(*mod) {
			expected = strings_.NewStrings()
		} else if expected.Contains(_RPAREN) && !expected.Contains(_DIGIT) && r == ')' && isValidKind(*mod) {
			mod.ToTurn = 1
			expected = strings_.NewStrings()
		} else {
			return nil
		}
	}

	return mod
}

func isValidKind(mod Modifier) bool {
	return _KINDS.Contains(mod.Kind)
}
