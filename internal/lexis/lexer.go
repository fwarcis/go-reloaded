package lexis

type Lexer struct {
	Lexemes Lexemes
}

func (lxr *Lexer) Add(text string) {
	rawLexemes := separateByStopRune(text).Elements

	for i := range rawLexemes {
		if len(rawLexemes)-(i+4) < 0 {
			break
		}

		lexeme1 := &rawLexemes[i]
		lexeme2 := &rawLexemes[i+1]
		lexeme3 := &rawLexemes[i+2]
		lexeme4 := &rawLexemes[i+3]
		FourLexemesContent := lexeme1.Content + lexeme2.Content + lexeme3.Content + lexeme4.Content
		if modWithNumber := makeModifier(FourLexemesContent); modWithNumber != nil {
			lexeme1.Content = FourLexemesContent
			lexeme1.Modifier = *modWithNumber
			*lexeme2 = Lexeme{}
			*lexeme3 = Lexeme{}
			*lexeme4 = Lexeme{}
		} else if j, simpleMod := makeSimpleModifier(rawLexemes, i); simpleMod != nil {
			rawLexemes[j].Modifier = *simpleMod
		}
	}

	toAppend := Lexemes{Elements: rawLexemes}
	toAppend.RemoveAll(Lexeme{})
	lxr.Lexemes.Append(toAppend.Elements...)
}

func makeSimpleModifier(l []Lexeme, i int) (int, *Modifier) {
	for j, lexeme := range l[i : i+4] {
		simpleModOfCur := makeModifier(lexeme.Content)

		if simpleModOfCur != nil {
			return j, simpleModOfCur
		}
	}

	return -1, nil
}
