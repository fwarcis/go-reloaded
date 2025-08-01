package lexis

import (
	"slices"
	"unicode"
)

func makeModifier(content string) *Modifier {
	expected := []string{LPAREN}
	mod := &Modifier{}

	for _, r := range content {
		if slices.Contains(expected, LPAREN) && r == '(' {
			expected = []string{MOD}
		} else if slices.Contains(expected, MOD) && r != ')' {
			mod.Kind += string(r)
			expected = []string{MOD, COMMA, RPAREN}
		} else if slices.Contains(expected, RPAREN) && r == ')' && isValidKind(*mod) {
			mod.ToTurn = 1
			expected = []string{}
			// } else if slices.Contains(expected, RPAREN) && slices.Contains(expected, DIGIT) && mod.ToTurn != 0 && r == ')' && isValidKind(*mod) {
			// 	return mod
		} else if slices.Contains(expected, COMMA) && r == ',' && isValidKind(*mod) {
			expected = []string{SPACE}
		} else if slices.Contains(expected, SPACE) && r == ' ' && isValidKind(*mod) {
			expected = []string{DIGIT}
		} else if slices.Contains(expected, DIGIT) && unicode.IsDigit(r) && isValidKind(*mod) {
			mod.ToTurn *= 10 + int(r-'0')
			expected = []string{DIGIT, RPAREN}
		} else {
			return nil
		}
	}

	return mod
}

// func makeModifier(content string) *Modifier {

// }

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
