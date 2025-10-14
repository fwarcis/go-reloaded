package syntax

import (
	"testing"

	"go-reloaded/internal/lexis"
	"go-reloaded/internal/semantics"
	"go-reloaded/pkg/tests"
)

func TestIndefiniteArticlesTranslating1(t *testing.T) {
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

func TestIndefiniteArticlesTranslating2(t *testing.T) {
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

func TestIndefiniteArticlesTranslating3(t *testing.T) {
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
			{Content: "and", Kind: lexis.CONJUCTION_L},
			{Content: "an", Kind: lexis.ARTICLE_L},
			{Content: "hourglass", Kind: lexis.WORD_L},
			{Content: "near", Kind: lexis.WORD_L},
			{Content: "an", Kind: lexis.ARTICLE_L},
			{Content: "university", Kind: lexis.WORD_L},
			{Content: ",", Kind: lexis.PWORD_PUNCT_L},
			{Content: "an", Kind: lexis.ARTICLE_L},
			{Content: "elephant", Kind: lexis.WORD_L},
			{Content: ",", Kind: lexis.PWORD_PUNCT_L},
			{Content: "and", Kind: lexis.CONJUCTION_L},
			{Content: "an", Kind: lexis.ARTICLE_L},
			{Content: "historic", Kind: lexis.WORD_L},
			{Content: "event", Kind: lexis.WORD_L},
			{Content: ".", Kind: lexis.PWORD_PUNCT_L},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}

func TestSample1(t *testing.T) {
	lxr := lexis.Lexer{}
	lxr.Add("it (cap) was the best of times, it was the worst of times (up) , it was the age of wisdom, it was the age of foolishness (cap, 6) , it was the epoch of belief, it was the epoch of incredulity, it was the season of Light, it was the season of darkness, it was the spring of hope, IT WAS THE (low, 3) winter of despair.")

	semantics.Execute(&lxr.Lexemes)
	CorrectArticles(&lxr.Lexemes)
	text := ToText(lxr.Lexemes)

	test := tests.Test[string]{
		T:        t,
		Expected: []string{"It was the best of times, it was the worst of TIMES, it was the age of wisdom, It Was The Age Of Foolishness, it was the epoch of belief, it was the epoch of incredulity, it was the season of Light, it was the season of darkness, it was the spring of hope, it was the winter of despair."},
		Got:      []string{text},
	}
	test.Check(test.Expected[0] == test.Got[0])
}

func TestSample2(t *testing.T) {
	lxr := lexis.Lexer{}
	lxr.Add("Simply add 42 (hex) and 10 (bin) and you will see the result is 68.")

	semantics.Execute(&lxr.Lexemes)
	CorrectArticles(&lxr.Lexemes)
	text := ToText(lxr.Lexemes)

	test := tests.Test[string]{
		T:        t,
		Expected: []string{"Simply add 66 and 2 and you will see the result is 68."},
		Got:      []string{text},
	}
	test.Check(test.Expected[0] == test.Got[0])
}

func TestSample3(t *testing.T) {
	lxr := lexis.Lexer{}
	lxr.Add("There is no greater agony than bearing a untold story inside you.")

	semantics.Execute(&lxr.Lexemes)
	CorrectArticles(&lxr.Lexemes)
	text := ToText(lxr.Lexemes)

	test := tests.Test[string]{
		T:        t,
		Expected: []string{"There is no greater agony than bearing an untold story inside you."},
		Got:      []string{text},
	}
	test.Check(test.Expected[0] == test.Got[0])
}

func TestSample4(t *testing.T) {
	lxr := lexis.Lexer{}
	lxr.Add("Punctuation tests are ... kinda boring ,what do you think ?")

	semantics.Execute(&lxr.Lexemes)
	CorrectArticles(&lxr.Lexemes)
	text := ToText(lxr.Lexemes)

	test := tests.Test[string]{
		T:        t,
		Expected: []string{"Punctuation tests are... kinda boring, what do you think?"},
		Got:      []string{text},
	}
	test.Check(test.Expected[0] == test.Got[0])
}

func TestSample5(t *testing.T) {
	lxr := lexis.Lexer{}
	lxr.Add("call an (people) For Real")

	semantics.Execute(&lxr.Lexemes)
	CorrectArticles(&lxr.Lexemes)
	text := ToText(lxr.Lexemes)

	test := tests.Test[string]{
		T:        t,
		Expected: []string{"call a (people) For Real"},
		Got:      []string{text},
	}
	test.Check(test.Expected[0] == test.Got[0])
}

func TestSample6(t *testing.T) {
	lxr := lexis.Lexer{}
	lxr.Add("call an (people) For Real")

	semantics.Execute(&lxr.Lexemes)
	CorrectArticles(&lxr.Lexemes)
	text := ToText(lxr.Lexemes)

	test := tests.Test[string]{
		T:        t,
		Expected: []string{"call a (people) For Real"},
		Got:      []string{text},
	}
	test.Check(test.Expected[0] == test.Got[0])
}

func TestSample7(t *testing.T) {
	lxr := lexis.Lexer{}
	lxr.Add("A apple fell from a old tree where a honest man saw an unicorn and an hourglass near a university, an elephant, and a historic event.")

	semantics.Execute(&lxr.Lexemes)
	CorrectArticles(&lxr.Lexemes)
	text := ToText(lxr.Lexemes)

	test := tests.Test[string]{
		T:        t,
		Expected: []string{"An apple fell from an old tree where an honest man saw an unicorn and an hourglass near an university, an elephant, and an historic event."},
		Got:      []string{text},
	}
	test.Check(test.Expected[0] == test.Got[0])
}

func TestSample8(t *testing.T) {
	lxr := lexis.Lexer{}
	lxr.Add("I am exactly how they describe me: ' awesome '.")

	semantics.Execute(&lxr.Lexemes)
	CorrectArticles(&lxr.Lexemes)
	text := ToText(lxr.Lexemes)

	test := tests.Test[string]{
		T:        t,
		Expected: []string{"I am exactly how they describe me: 'awesome'."},
		Got:      []string{text},
	}
	test.Check(test.Expected[0] == test.Got[0])
}

func TestSample9(t *testing.T) {
	lxr := lexis.Lexer{}
	lxr.Add("As Elton John said:'I am the most well-known homosexual in the world '.")

	semantics.Execute(&lxr.Lexemes)
	CorrectArticles(&lxr.Lexemes)
	text := ToText(lxr.Lexemes)

	test := tests.Test[string]{
		T:        t,
		Expected: []string{"As Elton John said: 'I am the most well-known homosexual in the world'."},
		Got:      []string{text},
	}
	test.Check(test.Expected[0] == test.Got[0])
}

func TestSample10(t *testing.T) {
	lxr := lexis.Lexer{}
	lxr.Add("a APPLE a APPLE")

	semantics.Execute(&lxr.Lexemes)
	CorrectArticles(&lxr.Lexemes)
	text := ToText(lxr.Lexemes)

	test := tests.Test[string]{
		T:        t,
		Expected: []string{"an APPLE an APPLE"},
		Got:      []string{text},
	}
	test.Check(test.Expected[0] == test.Got[0])
}

func TestSample11(t *testing.T) {
	lxr := lexis.Lexer{}
	lxr.Add("A APPLE AN APPLE")

	semantics.Execute(&lxr.Lexemes)
	CorrectArticles(&lxr.Lexemes)
	text := ToText(lxr.Lexemes)

	test := tests.Test[string]{
		T:        t,
		Expected: []string{"AN APPLE AN APPLE"},
		Got:      []string{text},
	}
	test.Check(test.Expected[0] == test.Got[0])
}

func TestSample12(t *testing.T) {
	lxr := lexis.Lexer{}
	lxr.Add("An cat A cat")

	semantics.Execute(&lxr.Lexemes)
	CorrectArticles(&lxr.Lexemes)
	text := ToText(lxr.Lexemes)

	test := tests.Test[string]{
		T:        t,
		Expected: []string{"A cat A cat"},
		Got:      []string{text},
	}
	test.Check(test.Expected[0] == test.Got[0])
}

func TestSample13(t *testing.T) {
	lxr := lexis.Lexer{}
	lxr.Add("aN CAT a CAT")

	semantics.Execute(&lxr.Lexemes)
	CorrectArticles(&lxr.Lexemes)
	text := ToText(lxr.Lexemes)

	test := tests.Test[string]{
		T:        t,
		Expected: []string{"a CAT a CAT"},
		Got:      []string{text},
	}
	test.Check(test.Expected[0] == test.Got[0])
}

func TestSample14(t *testing.T) {
	lxr := lexis.Lexer{}
	lxr.Add("AN CAT A CAT")

	semantics.Execute(&lxr.Lexemes)
	CorrectArticles(&lxr.Lexemes)
	text := ToText(lxr.Lexemes)

	test := tests.Test[string]{
		T:        t,
		Expected: []string{"A CAT A CAT"},
		Got:      []string{text},
	}
	test.Check(test.Expected[0] == test.Got[0])
}

func TestModifierLikeCase(t *testing.T) {
	lxr := lexis.Lexer{}
	lxr.Add("space in \"i(up)’ll\" after editing with the program is normal behavior")

	semantics.Execute(&lxr.Lexemes)
	CorrectArticles(&lxr.Lexemes)
	text := ToText(lxr.Lexemes)

	test := tests.Test[string]{
		T:        t,
		Expected: []string{"space in \"I ’ll\" after editing with the program is normal behavior"},
		Got:      []string{text},
	}
	test.Check(test.Expected[0] == test.Got[0])
}

func TestQuotes(t *testing.T) {
	lxr := lexis.Lexer{}
	lxr.Add("She said:\"Instructions just says:'an... AA  A A A   A    !!   ?!'     ...\".")

	semantics.Execute(&lxr.Lexemes)
	CorrectArticles(&lxr.Lexemes)
	text := ToText(lxr.Lexemes)

	test := tests.Test[string]{
		T:        t,
		Expected: []string{"She said: \"Instructions just says: 'an... AA A A A A!!?!'...\"."},
		Got:      []string{text},
	}
	test.Check(test.Expected[0] == test.Got[0])
}
