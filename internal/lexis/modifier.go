package lexis

import (
	"errors"
	"strings"
	"unicode"

	"go-reloaded/pkg/collections"
)

type Modifier struct {
	Kind   string
	ToTurn uint
}

const (
	_LEXEMES_FOR_MOD_WITHOUT_NUM    = 3
	_LEXEMES_FOR_MOD_WITH_NUM_PARTS = 5
)

const (
	_LPAREN_R = "("
	_RPAREN_R = ")"
	_COMMA_R  = ","
)

const (
	_MOD_R      = "MOD_RUNE"
	_NEG_SIGN_R = "SIGN_RUNE"
	_DIGIT_R    = "DIGIT_RUNE"
)

const (
	TO_TURN_LIM = 9999999
)

func modWithoutNum(content string) *Modifier {
	runes := []rune(content)
	expected := collections.NewCollection(_LPAREN_R)
	mod := &Modifier{}

	for i, r := range content {
		if expected.Contains(_LPAREN_R) && r == '(' {
			expected = collections.NewCollection(_MOD_R)
		} else if expected.Contains(_MOD_R) && r != ',' && r != ')' && i+1 != len(runes) {
			mod.Kind += kind(string(r))
			expected = collections.NewCollection(_MOD_R, _RPAREN_R)
		} else if expected.Contains(_RPAREN_R) && r == ')' && isValidKind(mod.Kind) && i+1 == len(runes) {
			mod.ToTurn = 1
			expected = collections.NewCollection[string]()
		} else {
			return nil
		}
	}

	if expected.Len() != 0 {
		return nil
	}

	return mod
}

func modWithNum(content string) (*Modifier, error) {
	runes := []rune(content)
	expected := collections.NewCollection(_LPAREN_R)
	mod := &Modifier{}
	negative := false
	errMessage := ""

	for i, r := range content {
		if expected.Contains(_LPAREN_R) && r == '(' {
			expected = collections.NewCollection(_MOD_R)
		} else if expected.Contains(_MOD_R) && r != ',' && r != ')' && i+1 != len(runes) {
			mod.Kind += kind(string(r))
			expected = collections.NewCollection(_MOD_R, _COMMA_R)
		} else if expected.Contains(_COMMA_R) && r == ',' && isValidKind(mod.Kind) && i+1 != len(runes) {
			expected = collections.NewCollection(_NEG_SIGN_R, _DIGIT_R)
		} else if expected.Contains(_NEG_SIGN_R) && r == '-' && i+1 != len(runes) {
			negative = true
			errMessage = modWithNumParsingErrMessage("negative value got")
			expected = collections.NewCollection(_DIGIT_R, _RPAREN_R)
		} else if expected.Contains(_DIGIT_R) && mod.ToTurn >= TO_TURN_LIM && unicode.IsDigit(r) && i+1 != len(runes) {
			mod.ToTurn = TO_TURN_LIM
			errMessage = modWithNumParsingErrMessage("value out of limit")
		} else if expected.Contains(_DIGIT_R) && mod.ToTurn != TO_TURN_LIM && unicode.IsDigit(r) && i+1 != len(runes) {
			if negative {
				mod.ToTurn = 0
			} else {
				digit := uint(r - '0')
				mod.ToTurn = mod.ToTurn*10 + digit
			}
			expected = collections.NewCollection(_DIGIT_R, _RPAREN_R)
		} else if expected.Contains(_DIGIT_R) && expected.Contains(_RPAREN_R) && r == ')' && isValidKind(mod.Kind) && i+1 == len(runes) {
			expected = collections.NewCollection[string]()
		} else {
			return nil, nil
		}
	}

	if errMessage != "" {
		return nil, errors.New(errMessage)
	} else if expected.Len() != 0 {
		return nil, nil
	}
	return mod, nil
}

func modWithNumParsingErrMessage(s string) string {
	return "lexis.modWithNum: parsing: " + s
}

func kind(s string) string {
	return strings.ToLower(s)
}
