package lexis

func separateBySpaceOrEOL(text string) Lexemes {
	runes := []rune(text)
	lexeme := Lexeme{Content: ""}
	lexemes := Lexemes{}

	for i, r := range runes {
		if !isSpaceOrEOL(r) {
			lexeme.Content += string(r)
		}

		if (isSpaceOrEOL(r) || isEnd(i, runes)) && lexeme.Content != "" {
			lexemes.Append(lexeme)
			lexeme = Lexeme{}
		}
	}

	return lexemes
}

func isSpaceOrEOL(r rune) bool {
	return r == ' ' || r == '\n'
}

func isEnd(i int, runes []rune) bool {
	return i == len(runes)-1
}
