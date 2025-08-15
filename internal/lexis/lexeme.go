package lexis

import (
	"unicode"

	"go-reloaded/pkg/collections"
)

type Lexemes = collections.Collection[Lexeme]

type Lexeme struct {
	Content  string
	Kind     string
	Modifier Modifier
}

type Modifier struct {
	Kind   string
	ToTurn int
}

func separateByStopRune(text string) Lexemes {
	runes := []rune(text)
	lexeme := Lexeme{Content: ""}
	lexemes := Lexemes{}

	for i, r := range runes {
		if !isStopRune(r) {
			lexeme.Content += string(r)
		} else if isStopRune(r) && lexeme.Content != "" {
			lexeme.Kind = WORD
			lexemes.Append(lexeme)
			lexeme = Lexeme{}
		}

		if isStopRune(r) {
			lexemes.Append(Lexeme{Content: string(r), Kind: PUNCT})
		}

		if ends(i, runes) && lexeme.Content != "" {
			lexeme.Kind = WORD
			lexemes.Append(lexeme)
		}
	}

	return lexemes
}

func makeModifier(content string) *Modifier {
	runes := []rune(content)
	expected := collections.NewCollection(_LPAREN)
	mod := &Modifier{}

	for i, r := range content {
		if expected.Contains(_LPAREN) && r == '(' {
			expected = collections.NewCollection(_MOD)
		} else if expected.Contains(_MOD) && r != ',' && r != ')' && !ends(i, runes) {
			mod.Kind += string(r)
			expected = collections.NewCollection(_MOD, _COMMA, _RPAREN)
		} else if expected.Contains(_COMMA) && r == ',' && validKind(*mod) && !ends(i, runes) {
			expected = collections.NewCollection(_SPACE)
		} else if expected.Contains(_SPACE) && r == ' ' && !ends(i, runes) {
			expected = collections.NewCollection(_DIGIT)
		} else if expected.Contains(_DIGIT) && unicode.IsDigit(r) && !ends(i, runes) {
			digit := int(r - '0')
			mod.ToTurn = mod.ToTurn*10 + digit
			expected = collections.NewCollection(_DIGIT, _RPAREN)
		} else if expected.Contains(_RPAREN) && expected.Contains(_DIGIT) && r == ')' && validKind(*mod) && ends(i, runes) {
			expected = collections.NewCollection[string]()
		} else if expected.Contains(_RPAREN) && !expected.Contains(_DIGIT) && r == ')' && validKind(*mod) && ends(i, runes) {
			mod.ToTurn = 1
			expected = collections.NewCollection[string]()
		} else {
			return nil
		}
	}

	return mod
}
