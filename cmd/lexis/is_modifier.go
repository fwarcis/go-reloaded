package lexis

import (
	"slices"
	"unicode"
)

func isModifier(content string) bool {
	expected := []string{LPAREN}
	indexExpectedModifier := 0

	for _, r := range []rune(content) {
		if slices.Contains(expected, LPAREN) && r == '(' {
			expected = []string{CAP}
		} else if slices.Contains(expected, CAP) && r == rune(CAP[indexExpectedModifier]) && indexExpectedModifier < len(CAP)-1 {
			indexExpectedModifier++
		} else if slices.Contains(expected, CAP) && r == rune(CAP[indexExpectedModifier]) && indexExpectedModifier == len(CAP)-1 {
			expected = []string{COMMA}
		} else if slices.Contains(expected, COMMA) && r == ',' {
			expected = []string{SPACE}
		} else if slices.Contains(expected, SPACE) && r == ' ' {
			expected = []string{DIGIT}
		} else if slices.Contains(expected, DIGIT) && unicode.IsDigit(r) {
			expected = []string{DIGIT, RPAREN}
		} else if slices.Contains(expected, RPAREN) && r == ')' {
			return true
		} else {
			return false
		}
	}

	return false
}
