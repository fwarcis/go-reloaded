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
	isOpeningQuotationMark := false

	for i, current := range lexemes.Elements {
		res += current.Content

		if i == len(lexemes.Elements)-1 {
			break
		}

		next := lexemes.Elements[i+1]
		if !isOpeningQuotationMark && next.Kind == lexis.QUOTE_PUNCTS_L {
			isOpeningQuotationMark = true
		}

		if spaceNeeded(current, next, isOpeningQuotationMark) {
			res += " "
		}

		// if l.Kind == lexis.QUOTE_PUNCTS_L && quotation_mark_counter == 0 {
		// 	quotation_mark_counter++
		// } else if quotation_mark_counter == 1 {
		// 	quotation_mark_counter = 0
		// }
	}

	return res
}

func spaceNeeded(current, next lexis.Lexeme, isOpeningQuotationMark bool) bool {
	return isWordsAndArticlesVariations(current, next) ||
		isPrevWordPunctAndArticle(current, next) ||
		isPrevWordPunctAndWord(current, next) ||
		isArticleAndNextWordPunct(current, next) ||
		isWordAndNextWordPunct(current, next) ||
		isPrevWordPunctAndNextWordPunct(current, next) ||
		isPrevWordPunctAndQuoteMark(current, next) && isOpeningQuotationMark
}

func isWordsAndArticlesVariations(current, next lexis.Lexeme) bool {
	return current.Kind == lexis.WORD_L && next.Kind == lexis.WORD_L ||
		current.Kind == lexis.ARTICLE_L && next.Kind == lexis.WORD_L ||
		current.Kind == lexis.WORD_L && next.Kind == lexis.ARTICLE_L ||
		current.Kind == lexis.ARTICLE_L && next.Kind == lexis.ARTICLE_L
}

func isWordAndNextWordPunct(current, next lexis.Lexeme) bool {
	return current.Kind == lexis.WORD_L && next.Kind == lexis.NWORD_PUNCT_L
}

func isPrevWordPunctAndNextWordPunct(current, next lexis.Lexeme) bool {
	return current.Kind == lexis.PWORD_PUNCT_L && next.Kind == lexis.NWORD_PUNCT_L
}

func isPrevWordPunctAndWord(current, next lexis.Lexeme) bool {
	return current.Kind == lexis.PWORD_PUNCT_L && next.Kind == lexis.WORD_L
}

func isPrevWordPunctAndArticle(current, next lexis.Lexeme) bool {
	return current.Kind == lexis.PWORD_PUNCT_L && next.Kind == lexis.ARTICLE_L
}

func isArticleAndNextWordPunct(current, next lexis.Lexeme) bool {
	return current.Kind == lexis.ARTICLE_L && next.Kind == lexis.NWORD_PUNCT_L
}

func isPrevWordPunctAndQuoteMark(current, next lexis.Lexeme) bool {
	return current.Kind == lexis.PWORD_PUNCT_L && next.Kind == lexis.QUOTE_PUNCTS_L
}
