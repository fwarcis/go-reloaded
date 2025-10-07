package syntax

import (
	"testing"

	"go-reloaded/internal/lexis"
	"go-reloaded/pkg/tests"
)

func TestIndefiniteArticlesTranslatingSample1(t *testing.T) {
	lxr := lexis.Lexer{}
	lxr.Add("There is no greater agony than bearing a untold story inside you.")

	CorrectArticles(&lxr.Lexemes)

	test := tests.Test[lexis.Lexeme]{
		T: t,
		Expected: []lexis.Lexeme{
			{Content: "There", Kind: lexis.WORD_L},
			{Content: "is", Kind: lexis.WORD_L},
			{Content: "no", Kind: lexis.WORD_L},
			{Content: "greater", Kind: lexis.WORD_L},
			{Content: "agony", Kind: lexis.WORD_L},
			{Content: "than", Kind: lexis.WORD_L},
			{Content: "bearing", Kind: lexis.WORD_L},
			{Content: "an", Kind: lexis.ARTICLE_L},
			{Content: "untold", Kind: lexis.WORD_L},
			{Content: "story", Kind: lexis.WORD_L},
			{Content: "inside", Kind: lexis.WORD_L},
			{Content: "you", Kind: lexis.WORD_L},
			{Content: ".", Kind: lexis.PWORD_PUNCT_L},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}

func TestIndefiniteArticlesTranslatingSample2(t *testing.T) {
	lxr := lexis.Lexer{}
	lxr.Add("call an (people) For Real")

	CorrectArticles(&lxr.Lexemes)

	test := tests.Test[lexis.Lexeme]{
		T: t,
		Expected: []lexis.Lexeme{
			{Content: "call", Kind: lexis.WORD_L},
			{Content: "a", Kind: lexis.ARTICLE_L},
			{Content: "(", Kind: lexis.NWORD_PUNCT_L},
			{Content: "people", Kind: lexis.WORD_L},
			{Content: ")", Kind: lexis.PWORD_PUNCT_L},
			{Content: "For", Kind: lexis.WORD_L},
			{Content: "Real", Kind: lexis.WORD_L},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}

func TestIndefiniteArticlesTranslatingSample3(t *testing.T) {
	lxr := lexis.Lexer{}
	lxr.Add("A apple fell from a old tree where a honest man saw an unicorn and an hourglass near a university, an elephant, and a historic event.")

	CorrectArticles(&lxr.Lexemes)

	test := tests.Test[lexis.Lexeme]{
		T: t,
		Expected: []lexis.Lexeme{
			{Content: "An", Kind: lexis.ARTICLE_L},
			{Content: "apple", Kind: lexis.WORD_L},
			{Content: "fell", Kind: lexis.WORD_L},
			{Content: "from", Kind: lexis.WORD_L},
			{Content: "an", Kind: lexis.ARTICLE_L},
			{Content: "old", Kind: lexis.WORD_L},
			{Content: "tree", Kind: lexis.WORD_L},
			{Content: "where", Kind: lexis.WORD_L},
			{Content: "an", Kind: lexis.ARTICLE_L},
			{Content: "honest", Kind: lexis.WORD_L},
			{Content: "man", Kind: lexis.WORD_L},
			{Content: "saw", Kind: lexis.WORD_L},
			{Content: "an", Kind: lexis.ARTICLE_L},
			{Content: "unicorn", Kind: lexis.WORD_L},
			{Content: "and", Kind: lexis.WORD_L},
			{Content: "an", Kind: lexis.ARTICLE_L},
			{Content: "hourglass", Kind: lexis.WORD_L},
			{Content: "near", Kind: lexis.WORD_L},
			{Content: "an", Kind: lexis.ARTICLE_L},
			{Content: "university", Kind: lexis.WORD_L},
			{Content: ",", Kind: lexis.PWORD_PUNCT_L},
			{Content: "an", Kind: lexis.ARTICLE_L},
			{Content: "elephant", Kind: lexis.WORD_L},
			{Content: ",", Kind: lexis.PWORD_PUNCT_L},
			{Content: "and", Kind: lexis.WORD_L},
			{Content: "an", Kind: lexis.ARTICLE_L},
			{Content: "historic", Kind: lexis.WORD_L},
			{Content: "event", Kind: lexis.WORD_L},
			{Content: ".", Kind: lexis.PWORD_PUNCT_L},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}
