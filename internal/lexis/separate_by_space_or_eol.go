package lexis

import (
	"unicode"
)

func separateBySpace(text string) Lexemes {
	runes := []rune(text)
	lexeme := Lexeme{Content: ""}
	lexemes := Lexemes{}

	for i, r := range runes {
		if !unicode.IsSpace(r) {
			lexeme.Content += string(r)
		}

		if (unicode.IsSpace(r) || isEnd(i, runes)) && lexeme.Content != "" {
			lexemes.Append(lexeme)
			lexeme = Lexeme{}
		}
	}

	return lexemes
}

func isEnd(i int, runes []rune) bool {
	return i == len(runes)-1
}
