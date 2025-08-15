package semantics

import "go-reloaded/internal/lexis"

func Execute(lexemes lexis.Lexemes) lexis.Lexemes {
	lexemes.Reverse()

	var mod lexis.Modifier = lexis.Modifier{}
	var modFunc ModFunc = nil

	for i := range lexemes.Elements {
		l := &lexemes.Elements[i]
		if l.Kind == lexis.MOD {
			modFunc = choose(l.Modifier.Kind)
			mod = l.Modifier
			*l = lexis.Lexeme{}
		} else if l.Kind == lexis.WORD && modFunc != nil && mod.ToTurn > 0 {
			l.Content = modFunc(l.Content)
			mod.ToTurn--
		}
	}

	lexemes.RemoveAll(lexis.Lexeme{})
	lexemes.Reverse()
	return lexemes
}
