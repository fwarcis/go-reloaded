package lexis

import (
	"unicode"

	"go-reloaded/pkg/strings_"
)

func makeModifier(content string) *Modifier {
	expected := strings_.NewStrings(LPAREN)
	mod := &Modifier{}

	for _, r := range content {
		if expected.Contains(LPAREN) && r == '(' {
			expected = strings_.NewStrings(MOD)
		} else if expected.Contains(MOD) && r != ',' && r != ')' {
			mod.Kind += string(r)
			expected = strings_.NewStrings(MOD, COMMA, RPAREN)
		} else if expected.Contains(COMMA) && r == ',' && isValidKind(*mod) {
			expected = strings_.NewStrings(SPACE)
		} else if expected.Contains(SPACE) && r == ' ' {
			expected = strings_.NewStrings(DIGIT)
		} else if expected.Contains(DIGIT) && unicode.IsDigit(r) {
			digit := int(r - '0')
			mod.ToTurn = mod.ToTurn*10 + digit
			expected = strings_.NewStrings(DIGIT, RPAREN)
		} else if expected.Contains(RPAREN) && expected.Contains(DIGIT) && r == ')' && isValidKind(*mod) {
			expected = strings_.NewStrings()
		} else if expected.Contains(RPAREN) && !expected.Contains(DIGIT) && r == ')' && isValidKind(*mod) {
			mod.ToTurn = 1
			expected = strings_.NewStrings()
		} else {
			return nil
		}
	}

	return mod
}

func isValidKind(mod Modifier) bool {
	return KINDS.Contains(mod.Kind)
}
