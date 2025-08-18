package lexis

import (
	"go-reloaded/pkg/collections"
)

type Lexemes = collections.Collection[Lexeme]

const (
	WORD_L        = "word"
	PWORD_PUNCT_L = "punctuation close to previous word"
	NWORD_PUNCT_L = "punctuation close to next word"
	MOD_L         = "mod"
)

type Lexeme struct {
	Content  string
	Kind     string
	Modifier Modifier
}

func separateByStopRune(text string) Lexemes {
	runes := []rune(text)
	lexeme := Lexeme{}
	lexemes := Lexemes{}

	for i, r := range runes {
		if !isStopRune(r) {
			lexeme.Content += string(r)
		} else if isStopRune(r) && lexeme.Content != "" {
			lexeme.Kind = WORD_L
			lexemes.Append(lexeme)
			lexeme = Lexeme{}
		}

		if isStopRune(r) && r != ' ' && _PWORD_PUNCTS.Contains(string(r)) {
			lexemes.Append(Lexeme{Content: string(r), Kind: PWORD_PUNCT_L})
		} else if isStopRune(r) && r != ' ' && _NWORD_PUNCTS.Contains(string(r)) {
			lexemes.Append(Lexeme{Content: string(r), Kind: NWORD_PUNCT_L})
		}

		if ends(i, runes) && lexeme.Content != "" {
			lexeme.Kind = WORD_L
			lexemes.Append(lexeme)
		}
	}

	return lexemes
}
