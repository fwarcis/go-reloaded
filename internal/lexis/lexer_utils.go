package lexis

import (
	"unicode"

	"go-reloaded/pkg/collections"
)

func separateBySpace(text string) Lexemes {
	runes := []rune(text)
	lexeme := Lexeme{Content: ""}
	lexemes := Lexemes{}

	for i, r := range runes {
		if !isStopRune(r) {
			lexeme.Content += string(r)
		} else {
			lexemes.Append(lexeme)
			lexemes.Append(Lexeme{Content: string(r)})
			lexeme = Lexeme{}
		}

		if (isStopRune(r) || isEnd(i, runes)) && lexeme.Content != "" {
			lexemes.Append(lexeme)
			lexeme = Lexeme{}
		}
	}

	return lexemes
}

func isStopRune(r rune) bool {
	return unicode.IsSpace(r) || unicode.IsPunct(r)
}

func makeModifier(content string) *Modifier {
	expected := collections.NewCollection(_LPAREN)
	mod := &Modifier{}

	for _, r := range content {
		if expected.Contains(_LPAREN) && r == '(' {
			expected = collections.NewCollection(_MOD)
		} else if expected.Contains(_MOD) && r != ',' && r != ')' {
			mod.Kind += string(r)
			expected = collections.NewCollection(_MOD, _COMMA, _RPAREN)
		} else if expected.Contains(_COMMA) && r == ',' && isValidKind(*mod) {
			expected = collections.NewCollection(_SPACE)
		} else if expected.Contains(_SPACE) && r == ' ' {
			expected = collections.NewCollection(_DIGIT)
		} else if expected.Contains(_DIGIT) && unicode.IsDigit(r) {
			digit := int(r - '0')
			mod.ToTurn = mod.ToTurn*10 + digit
			expected = collections.NewCollection(_DIGIT, _RPAREN)
		} else if expected.Contains(_RPAREN) && expected.Contains(_DIGIT) && r == ')' && isValidKind(*mod) {
			expected = collections.NewCollection[string]()
		} else if expected.Contains(_RPAREN) && !expected.Contains(_DIGIT) && r == ')' && isValidKind(*mod) {
			mod.ToTurn = 1
			expected = collections.NewCollection[string]()
		} else {
			return nil
		}
	}

	return mod
}

func isEnd(i int, runes []rune) bool {
	return i == len(runes)-1
}

func isValidKind(mod Modifier) bool {
	return _KINDS.Contains(mod.Kind)
}
