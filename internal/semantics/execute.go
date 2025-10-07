package semantics

import (
	"go-reloaded/internal/lexis"
)

func Execute(lexemes *lexis.Lexemes) {
	for i := range lexemes.Elements {
		lexeme := &lexemes.Elements[i]
		if lexeme.Kind == lexis.MOD_L {
			applyMods(lexemes, lexeme, i)
		}
	}

	lexemes.RemoveAll(lexis.Lexeme{})
}

func applyMods(lexemes *lexis.Lexemes, modLexeme *lexis.Lexeme, lexemeIndex int) {
	var modify Modify = nil
	modify = choose(modLexeme.Modifier.Kind)
	turned := 0
	for i := 0; turned < modLexeme.Modifier.ToTurn && lexemeIndex-1-turned >= 0 && lexemeIndex-1-i >= 0; i++ {
		lexemeToMod := &lexemes.Elements[lexemeIndex-1-i]

		if !modifiable(lexemeToMod.Kind) {
			continue
		}

		lexemeToMod.Content = modify(lexemeToMod.Content)
		turned++
	}
	*modLexeme = lexis.Lexeme{}
}
