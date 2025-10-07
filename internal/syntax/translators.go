package syntax

import (
	"strings"

	"go-reloaded/internal/lexis"
)

func CorrectArticles(lexemes *lexis.Lexemes) {
	var article *lexis.Lexeme = nil

	for i := range lexemes.Elements {
		lexeme := &lexemes.Elements[i]

		if lexeme.Kind == lexis.ARTICLE_L {
			article = lexeme
			continue
		}

		lexemeFirstLetter := []rune(lexeme.Content)[0]
		if article != nil && lexeme.Kind == lexis.WORD_L {
			if strings.ToLower(article.Content) == "a" && _AN_TRIGGERS_R.Contains(lexemeFirstLetter) {
				article.Content += "n"
			} else if strings.ToLower(article.Content) == "an" && !_AN_TRIGGERS_R.Contains(lexemeFirstLetter) {
				article.Content = article.Content[:1]
			}
			article = nil
		}
	}
}

func ToText(lexemes lexis.Lexemes) string {
	res := ""
	quotation_mark_counter := 0

	for i, l := range lexemes.Elements {
		res += l.Content

		if i == len(lexemes.Elements)-1 {
			break
		}

		if (l.Kind == lexis.PWORD_PUNCT_L && lexemes.Elements[i+1].Kind != lexis.PWORD_PUNCT_L ||
			(l.Kind == lexis.WORD_L || l.Kind == lexis.ARTICLE_L) && lexemes.Elements[i+1].Kind != lexis.PWORD_PUNCT_L) && l.Kind != lexis.QUOTE_PUNCTS_L ||
			lexemes.Elements[i+1].Kind == lexis.QUOTE_PUNCTS_L && quotation_mark_counter == 0 ||
			l.Kind == lexis.QUOTE_PUNCTS_L && quotation_mark_counter == 1 {
			res += " "
		}

		if l.Kind == lexis.QUOTE_PUNCTS_L && quotation_mark_counter == 0 {
			quotation_mark_counter++
		} else if quotation_mark_counter == 1 {
			quotation_mark_counter = 0
		}
	}

	return res
}
