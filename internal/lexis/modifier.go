package lexis

import (
	"strings"
	"unicode"

	"go-reloaded/pkg/collections"
)

type Modifier struct {
	Kind   string
	ToTurn int
}

const (
	MOD_WITHOUT_NUM_PARTS = 3
	MOD_WITH_NUM_PARTS    = 5
)

const (
	_LPAREN_R = "("
	_RPAREN_R = ")"
	_COMMA_R  = ","
)

const (
	_MOD_R   = "MOD_RUNE"
	_DIGIT_R = "DIGIT_RUNE"
)

func makeModWithoutNum(content string) *Modifier {
	runes := []rune(content)
	expected := collections.NewCollection(_LPAREN_R)
	mod := &Modifier{}

	for i, r := range content {
		if expected.Contains(_LPAREN_R) && r == '(' {
			expected = collections.NewCollection(_MOD_R)
		} else if expected.Contains(_MOD_R) && r != ',' && r != ')' && !ends(i, runes) {
			mod.Kind += strings.ToLower(string(r))
			expected = collections.NewCollection(_MOD_R, _RPAREN_R)
		} else if expected.Contains(_RPAREN_R) && !expected.Contains(_DIGIT_R) && r == ')' && validKind(*mod) && ends(i, runes) {
			mod.ToTurn = 1
			expected = collections.NewCollection[string]()
		} else {
			return nil
		}
	}

	return mod
}

func makeModWithNum(content string) *Modifier {
	runes := []rune(content)
	expected := collections.NewCollection(_LPAREN_R)
	mod := &Modifier{}

	for i, r := range content {
		if expected.Contains(_LPAREN_R) && r == '(' {
			expected = collections.NewCollection(_MOD_R)
		} else if expected.Contains(_MOD_R) && r != ',' && r != ')' && !ends(i, runes) {
			mod.Kind += strings.ToLower(string(r))
			expected = collections.NewCollection(_MOD_R, _COMMA_R)
		} else if expected.Contains(_COMMA_R) && r == ',' && validKind(*mod) && !ends(i, runes) {
			expected = collections.NewCollection(_DIGIT_R)
		} else if expected.Contains(_DIGIT_R) && unicode.IsDigit(r) && !ends(i, runes) {
			digit := int(r - '0')
			mod.ToTurn = mod.ToTurn*10 + digit
			expected = collections.NewCollection(_DIGIT_R, _RPAREN_R)
		} else if expected.Contains(_RPAREN_R) && expected.Contains(_DIGIT_R) && r == ')' && validKind(*mod) && ends(i, runes) {
			expected = collections.NewCollection[string]()
		} else {
			return nil
		}
	}

	return mod
}
