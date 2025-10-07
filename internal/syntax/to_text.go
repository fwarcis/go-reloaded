package syntax

import (
	"go-reloaded/internal/lexis"
)

func CorrectArticles(lexemes lexis.Lexemes) {
	// for i := range lexemes.Elements {
	// 	lexeme := &lexemes.Elements[i]
	// 	if lexeme.Kind == lexis.MOD_L {
	// 		modify = choose(lexeme.Modifier.Kind)
	// 		turned := 0
	// 		for j := 0; turned < lexeme.Modifier.ToTurn && i-1-turned >= 0 && i-1-j >= 0; j++ {
	// 			lexeme_ := &lexemes.Elements[i-1-j]

	// 			if lexeme_.Kind != lexis.WORD_L {
	// 				continue
	// 			}

	// 			lexeme_.Content = modify(lexeme_.Content)
	// 			turned++
	// 		}
	// 		*lexeme = lexis.Lexeme{}
	// 	}
	// }
}

func ToText(lexemes lexis.Lexemes) string {
	res := ""

	for i, l := range lexemes.Elements {
		res += l.Content

		if i == len(lexemes.Elements)-1 {
			break
		}

		if l.Kind == lexis.PWORD_PUNCT_L || l.Kind == lexis.WORD_L && lexemes.Elements[i+1].Kind != lexis.PWORD_PUNCT_L {
			res += " "
		}
	}

	return res
}
