package syntax

import (
	"go-reloaded/internal/lexis"
)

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
