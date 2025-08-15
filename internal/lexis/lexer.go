package lexis

type Lexer struct {
	Lexemes Lexemes
}

func (lxr *Lexer) Add(text string) {
	rawLexemes := separateByStopRune(text)

	for i := 0; i < len(rawLexemes.Elements)-3; i++ {
		curLexeme := &rawLexemes.Elements[i]
		commaLexeme := &rawLexemes.Elements[i+1]
		whitespaceLexeme := &rawLexemes.Elements[i+2]
		numAndLparenLexeme := &rawLexemes.Elements[i+3]
		FourLexemesContent := curLexeme.Content + commaLexeme.Content + whitespaceLexeme.Content + numAndLparenLexeme.Content

		if modWithNumber := makeModifier(FourLexemesContent); modWithNumber != nil {
			curLexeme.Content = FourLexemesContent
			curLexeme.Modifier = *modWithNumber

			*commaLexeme = Lexeme{}
			*whitespaceLexeme = Lexeme{}
			*numAndLparenLexeme = Lexeme{}
		} else if simpleModOfCur := makeModifier(curLexeme.Content); simpleModOfCur != nil {
			curLexeme.Modifier = *simpleModOfCur
		}
	}

	rawLexemes.RemoveAll(Lexeme{})
	lxr.Lexemes.Append(rawLexemes.Elements...)
}
