package lexis

type Lexer struct {
	Lexemes Lexemes
}

func (lxr *Lexer) Add(text string) {
	rawLexemes := separateBySpaceOrEOL(text)

	for i := 0; i < len(rawLexemes.Elements)-1; i++ {
		curLexeme := &rawLexemes.Elements[i]
		nextLexeme := &rawLexemes.Elements[i+1]

		// println(curLexeme.Content + " " + nextLexeme.Content)

		if modWithNumber := makeModifier(curLexeme.Content + " " + nextLexeme.Content); modWithNumber != nil {
			*curLexeme = Lexeme{Modifier: *modWithNumber}
			*nextLexeme = Lexeme{}
		} else if simpleMod := makeModifier(curLexeme.Content); simpleMod != nil {
			*curLexeme = Lexeme{Modifier: *simpleMod}
		} else if simpleMod := makeModifier(nextLexeme.Content); simpleMod != nil {
			*curLexeme = Lexeme{Modifier: *simpleMod}
		}
	}

	for _, l := range rawLexemes.Elements {
		lxr.Lexemes.Append(l)
	}
}
