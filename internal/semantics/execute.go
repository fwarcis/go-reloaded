package semantics

import (
	"go-reloaded/internal/lexis"
	"go-reloaded/pkg/errors"
)

func Execute(lexemes *lexis.Lexemes) {
	for i := range lexemes.Elements {
		currentLexeme := &lexemes.Elements[i]
		if currentLexeme.Kind == lexis.MOD_L {
			err := applyMods(lexemes, currentLexeme, i)
			if err != nil {
				errors.PrintOnErr(err)
			}
		} else if i <= len(lexemes.Elements)-1 && currentLexeme.Kind == lexis.ARTICLE_L && lexemes.Elements[i+1].Kind == lexis.CONJUCTION_L {
			currentLexeme.Kind = lexis.WORD_L
		}
	}

	lexemes.RemoveAll(lexis.Lexeme{})
}

func applyMods(lexemes *lexis.Lexemes, modLexeme *lexis.Lexeme, lexemeIndex int) error {
	var modify Modify = nil
	modify = choose(modLexeme.Modifier.Kind)
	turned := 0
	for i := 0; uint(turned) < modLexeme.Modifier.ToTurn && lexemeIndex-1-turned >= 0 && lexemeIndex-1-i >= 0; i++ {
		lexemeToMod := &lexemes.Elements[lexemeIndex-1-i]
		if !modifiable(lexemeToMod.Kind) {
			continue
		}

		lexemeToModContent, err := modify(lexemeToMod.Content)
		if err != nil {
			*modLexeme = lexis.Lexeme{}
			return err
		}
		lexemeToMod.Content = lexemeToModContent
		turned++
	}
	*modLexeme = lexis.Lexeme{}
	return nil
}
