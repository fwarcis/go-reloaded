package lexis

type Lexer struct {
	Lexemes Lexemes
}

func (lxr *Lexer) Add(text string) {
	rawLexemes := separateBySpaceOrEOL(text)

	for i := 0; i < len(rawLexemes.Elements)-1; i++ {
		curLexeme := &rawLexemes.Elements[i]
		nextLexeme := &rawLexemes.Elements[i+1]

		mod := makeModifier(curLexeme.Content + " " + nextLexeme.Content)

		if mod != nil {
			*curLexeme = Lexeme{Modifier: mod}
			*nextLexeme = Lexeme{}
		}
	}

	for _, l := range rawLexemes.Elements {
		lxr.Lexemes.Append(l)
	}
}
