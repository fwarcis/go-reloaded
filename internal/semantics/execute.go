package semantics

import (
	"go-reloaded/internal/lexis"
)

func Execute(lexemes *lexis.Lexemes) {
	var modify Modify = nil

	for i := range lexemes.Elements {
		lexeme := &lexemes.Elements[i]
		if lexeme.Kind == lexis.MOD_L {
			modify = choose(lexeme.Modifier.Kind)
			turned := 0
			for j := 0; turned < lexeme.Modifier.ToTurn && i-1-turned >= 0 && i-1-j >= 0; j++ {
				lexeme_ := &lexemes.Elements[i-1-j]

				if lexeme_.Kind != lexis.WORD_L {
					continue
				}

				lexeme_.Content = modify(lexeme_.Content)
				turned++
			}
			*lexeme = lexis.Lexeme{}
		}
	}

	lexemes.RemoveAll(lexis.Lexeme{})
}
