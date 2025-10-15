package syntax

import (
	"strings"
	"unicode"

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
			if strings.ToLower(article.Content) == "a" && _AN_TRIGGERS_R.Contains(unicode.ToLower(lexemeFirstLetter)) {
				if article.Content == "a" {
					article.Content = "an"
				} else if article.Content == "A" && lexeme.Content == strings.ToUpper(lexeme.Content) {
					article.Content += "N"
				} else {
					article.Content += "n"
				}
			} else if strings.ToLower(article.Content) == "an" && !_AN_TRIGGERS_R.Contains(unicode.ToLower(lexemeFirstLetter)) {
				article.Content = article.Content[:1]
			}
			article = nil
		}
	}
}

func ToText(lexemes lexis.Lexemes) string {
	res := ""

	for i, current := range lexemes.Elements {
		res += current.Content

		if i == len(lexemes.Elements)-1 {
			break
		}

		next := lexemes.Elements[i+1]

		if spaceNeeded(current, next) {
			res += " "
		}
	}

	return res
}

func spaceNeeded(current, next lexis.Lexeme) bool {
	return isWordAndArticleVariations(current, next) ||
		isWordAndConjuctionVariations(current, next) ||
		isArticleAndConjuctionVariations(current, next) ||

		isWords(current, next) ||
		isArticles(current, next) ||
		isConjuctions(current, next) ||

		isPrevWordPunctAndWord(current, next) ||
		isPrevWordPunctAndArticle(current, next) ||
		isPrevWordPunctAndConjuction(current, next) ||
		isPrevWordPunctAndNextWordPunct(current, next) ||

		isWordAndNextWordPunct(current, next) ||
		isArticleAndNextWordPunct(current, next) ||
		isConjuctionAndNextWordPunct(current, next)
}

func isConjuctionAndNextWordPunct(current, next lexis.Lexeme) bool {
	return current.Kind == lexis.CONJUCTION_L && next.Kind == lexis.NWORD_PUNCT_L
}

func isWordAndConjuctionVariations(current, next lexis.Lexeme) bool {
	return current.Kind == lexis.WORD_L && next.Kind == lexis.CONJUCTION_L ||
		current.Kind == lexis.CONJUCTION_L && next.Kind == lexis.WORD_L
}

func isConjuctions(current, next lexis.Lexeme) bool {
	return current.Kind == lexis.CONJUCTION_L && next.Kind == lexis.CONJUCTION_L
}

func isArticles(current, next lexis.Lexeme) bool {
	return current.Kind == lexis.ARTICLE_L && next.Kind == lexis.ARTICLE_L
}

func isWords(current, next lexis.Lexeme) bool {
	return current.Kind == lexis.WORD_L && next.Kind == lexis.WORD_L
}

func isArticleAndConjuctionVariations(current, next lexis.Lexeme) bool {
	return current.Kind == lexis.ARTICLE_L && next.Kind == lexis.CONJUCTION_L ||
		current.Kind == lexis.CONJUCTION_L && next.Kind == lexis.ARTICLE_L
}

func isWordAndArticleVariations(current, next lexis.Lexeme) bool {
	return current.Kind == lexis.WORD_L && next.Kind == lexis.ARTICLE_L ||
		current.Kind == lexis.ARTICLE_L && next.Kind == lexis.WORD_L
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

func isPrevWordPunctAndConjuction(current, next lexis.Lexeme) bool {
	return current.Kind == lexis.PWORD_PUNCT_L && next.Kind == lexis.CONJUCTION_L
}

func isPrevWordPunctAndArticle(current, next lexis.Lexeme) bool {
	return current.Kind == lexis.PWORD_PUNCT_L && next.Kind == lexis.ARTICLE_L
}

func isArticleAndNextWordPunct(current, next lexis.Lexeme) bool {
	return current.Kind == lexis.ARTICLE_L && next.Kind == lexis.NWORD_PUNCT_L
}
