package lexis

import (
	"go-reloaded/pkg/collections"
)

type Lexemes = collections.Collection[Lexeme]

type Lexer struct {
	Lexemes Lexemes
}

func (lxr *Lexer) Add(text string) {
	rawLexemes := separateBySpace(text)

	for i := 0; i < len(rawLexemes.Elements)-1; i++ {
		curLexeme := &rawLexemes.Elements[i]
		nextLexeme := &rawLexemes.Elements[i+1]
		modLexemeContent := curLexeme.Content + " " + nextLexeme.Content

		if modWithNumber := makeModifier(modLexemeContent); modWithNumber != nil {
			curLexeme.Content = modLexemeContent
			curLexeme.Modifier = *modWithNumber

			nextLexeme = &Lexeme{}
		} else if simpleModOfCur := makeModifier(curLexeme.Content); simpleModOfCur != nil {
			curLexeme.Modifier = *simpleModOfCur
		} else if simpleModofNext := makeModifier(nextLexeme.Content); simpleModofNext != nil {
			nextLexeme.Modifier = *simpleModofNext
		}

		rawLexemes.RemoveAll(Lexeme{})
	}

	lxr.Lexemes.Append(rawLexemes.Elements...)
}
