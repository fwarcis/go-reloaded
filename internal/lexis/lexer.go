package lexis

type Lexer struct {
	Lexemes Lexemes
}

func (lxr *Lexer) Add(text string) {
	rawLexemes := separateByStopRune(text).Elements

	assignModifiersWithoutNumber(&rawLexemes)
	assignModifiersWithNumber(&rawLexemes)

	toAppend := Lexemes{Elements: rawLexemes}
	toAppend.RemoveAll(Lexeme{})
	lxr.Lexemes.Append(toAppend.Elements...)
}

func assignModifiersWithoutNumber(l *[]Lexeme) {
	for i := range *l {
		if m := makeModifier((*l)[i].Content); m != nil {
			(*l)[i].Kind = MOD
			(*l)[i].Modifier = *m
		}
	}
}

func assignModifiersWithNumber(l *[]Lexeme) {
	for i := range *l {
		if len(*l)-(i+4) < 0 {
			break
		}

		lexeme1 := &(*l)[i]
		lexeme2 := &(*l)[i+1]
		lexeme3 := &(*l)[i+2]
		lexeme4 := &(*l)[i+3]
		FourLexemesContent := lexeme1.Content + lexeme2.Content + lexeme3.Content + lexeme4.Content
		if modWithNumber := makeModifier(FourLexemesContent); modWithNumber != nil {
			lexeme1.Content = FourLexemesContent
			lexeme1.Kind = MOD
			lexeme1.Modifier = *modWithNumber
			*lexeme2 = Lexeme{}
			*lexeme3 = Lexeme{}
			*lexeme4 = Lexeme{}
		}
	}
}
