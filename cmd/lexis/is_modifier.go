package lexis

import (
	"slices"
	"unicode"
)

func makeModifier(content string) *Modifier {
	expected := []string{LPAREN}
	mod := &Modifier{}
	indexModifierKind := 0

	for _, r := range []rune(content) {
		if slices.Contains(expected, LPAREN) && r == '(' {
			expected = []string{MOD}
		} else if slices.Contains(expected, MOD) && r != ')' {
			mod.Kind += string(r)
			expected = []string{MOD, COMMA, RPAREN}
		} else if slices.Contains(expected, RPAREN) && r == ')' && isValidKind(*mod) {
			mod.ToTurn = 1
			return mod
		} else if slices.Contains(expected, COMMA) && r == ',' && isValidKind(*mod) {
			expected = []string{SPACE}
		} else if slices.Contains(expected, SPACE) && r == ' ' {
			expected = []string{DIGIT}
		} else if slices.Contains(expected, DIGIT) && unicode.IsDigit(r) {
			expected = []string{DIGIT, RPAREN}
		} else {
			return nil
		}
	}

	return nil
}

func isValidKind(mod Modifier) bool {
	return slices.Contains(KINDS, mod.Kind)
}

func contains(strs []string, vals ...string) bool {
	for _, s := range strs {
		if slices.Contains(vals, s) {
			return true
		}
	}

	return false
}
