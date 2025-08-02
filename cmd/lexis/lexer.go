package lexis

type Lexer struct {
	Lexemes Lexemes
}

func (lxr *Lexer) Add(text string) {
	rawLexemes := separateBySpaceOrEOL(text)

	for i := 0; i < len(rawLexemes.Elements)-1; i++ {
		curLexeme := &rawLexemes.Elements[i]
		nextLexeme := &rawLexemes.Elements[i+1]
		modLexemeContent := curLexeme.Content + " " + nextLexeme.Content

		if modWithNumber := makeModifier(modLexemeContent); modWithNumber != nil {
			curLexeme.Content = modLexemeContent
			curLexeme.Modifier = modWithNumber
			*nextLexeme = Lexeme{}
		} else if simpleModOfCur := makeModifier(curLexeme.Content); simpleModOfCur != nil {
			curLexeme.Modifier = simpleModOfCur
		} else if simpleModofNext := makeModifier(nextLexeme.Content); simpleModofNext != nil {
			nextLexeme.Modifier = simpleModofNext
		}
	}

	for _, l := range rawLexemes.Elements {
		lxr.Lexemes.Append(l)
	}
}
