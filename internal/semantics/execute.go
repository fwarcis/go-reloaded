package semantics

import "go-reloaded/internal/lexis"

func Execute(lexemes *lexis.Lexemes) {
	lexemes.Reverse()
	var mod lexis.Modifier = lexis.Modifier{}
	var modify Modify = nil

	for i := range lexemes.Elements {
		lexeme := &lexemes.Elements[i]
		if lexeme.Kind == lexis.MOD_L {
			modify = choose(lexeme.Modifier.Kind)
			mod = lexeme.Modifier
			*lexeme = lexis.Lexeme{}
		} else if lexeme.Kind == lexis.WORD_L && modify != nil && mod.ToTurn > 0 {
			lexeme.Content = modify(lexeme.Content)
			mod.ToTurn--
		}
	}

	lexemes.RemoveAll(lexis.Lexeme{})
	lexemes.Reverse()
}
