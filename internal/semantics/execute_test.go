package semantics

import (
	"testing"

	"go-reloaded/internal/lexis"
	"go-reloaded/pkg/tests"
)

func TestSample1(t *testing.T) {
	lxr := lexis.Lexer{}
	lxr.Add("it (cap) was the best of times, it was the worst of times (up) , it was the age of wisdom, it was the age of foolishness (cap, 6) , it was the epoch of belief, it was the epoch of incredulity, it was the season of Light, it was the season of darkness, it was the spring of hope, IT WAS THE (low, 3) winter of despair.")

	Execute(&lxr.Lexemes)

	test := tests.Test[lexis.Lexeme]{
		T: t,
		Expected: []lexis.Lexeme{
			{Content: "It", Kind: lexis.WORD_L},
			{Content: "was", Kind: lexis.WORD_L},
			{Content: "the", Kind: lexis.ARTICLE_L},
			{Content: "best", Kind: lexis.WORD_L},
			{Content: "of", Kind: lexis.WORD_L},
			{Content: "times", Kind: lexis.WORD_L},
			{Content: ",", Kind: lexis.PWORD_PUNCT_L},
			{Content: "it", Kind: lexis.WORD_L},
			{Content: "was", Kind: lexis.WORD_L},
			{Content: "the", Kind: lexis.ARTICLE_L},
			{Content: "worst", Kind: lexis.WORD_L},
			{Content: "of", Kind: lexis.WORD_L},
			{Content: "TIMES", Kind: lexis.WORD_L},
			{Content: ",", Kind: lexis.PWORD_PUNCT_L},
			{Content: "it", Kind: lexis.WORD_L},
			{Content: "was", Kind: lexis.WORD_L},
			{Content: "the", Kind: lexis.ARTICLE_L},
			{Content: "age", Kind: lexis.WORD_L},
			{Content: "of", Kind: lexis.WORD_L},
			{Content: "wisdom", Kind: lexis.WORD_L},
			{Content: ",", Kind: lexis.PWORD_PUNCT_L},
			{Content: "It", Kind: lexis.WORD_L},
			{Content: "Was", Kind: lexis.WORD_L},
			{Content: "The", Kind: lexis.ARTICLE_L},
			{Content: "Age", Kind: lexis.WORD_L},
			{Content: "Of", Kind: lexis.WORD_L},
			{Content: "Foolishness", Kind: lexis.WORD_L},
			{Content: ",", Kind: lexis.PWORD_PUNCT_L},
			{Content: "it", Kind: lexis.WORD_L},
			{Content: "was", Kind: lexis.WORD_L},
			{Content: "the", Kind: lexis.ARTICLE_L},
			{Content: "epoch", Kind: lexis.WORD_L},
			{Content: "of", Kind: lexis.WORD_L},
			{Content: "belief", Kind: lexis.WORD_L},
			{Content: ",", Kind: lexis.PWORD_PUNCT_L},
			{Content: "it", Kind: lexis.WORD_L},
			{Content: "was", Kind: lexis.WORD_L},
			{Content: "the", Kind: lexis.ARTICLE_L},
			{Content: "epoch", Kind: lexis.WORD_L},
			{Content: "of", Kind: lexis.WORD_L},
			{Content: "incredulity", Kind: lexis.WORD_L},
			{Content: ",", Kind: lexis.PWORD_PUNCT_L},
			{Content: "it", Kind: lexis.WORD_L},
			{Content: "was", Kind: lexis.WORD_L},
			{Content: "the", Kind: lexis.ARTICLE_L},
			{Content: "season", Kind: lexis.WORD_L},
			{Content: "of", Kind: lexis.WORD_L},
			{Content: "Light", Kind: lexis.WORD_L},
			{Content: ",", Kind: lexis.PWORD_PUNCT_L},
			{Content: "it", Kind: lexis.WORD_L},
			{Content: "was", Kind: lexis.WORD_L},
			{Content: "the", Kind: lexis.ARTICLE_L},
			{Content: "season", Kind: lexis.WORD_L},
			{Content: "of", Kind: lexis.WORD_L},
			{Content: "darkness", Kind: lexis.WORD_L},
			{Content: ",", Kind: lexis.PWORD_PUNCT_L},
			{Content: "it", Kind: lexis.WORD_L},
			{Content: "was", Kind: lexis.WORD_L},
			{Content: "the", Kind: lexis.ARTICLE_L},
			{Content: "spring", Kind: lexis.WORD_L},
			{Content: "of", Kind: lexis.WORD_L},
			{Content: "hope", Kind: lexis.WORD_L},
			{Content: ",", Kind: lexis.PWORD_PUNCT_L},
			{Content: "it", Kind: lexis.WORD_L},
			{Content: "was", Kind: lexis.WORD_L},
			{Content: "the", Kind: lexis.ARTICLE_L},
			{Content: "winter", Kind: lexis.WORD_L},
			{Content: "of", Kind: lexis.WORD_L},
			{Content: "despair", Kind: lexis.WORD_L},
			{Content: ".", Kind: lexis.PWORD_PUNCT_L},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}

func TestSample2(t *testing.T) {
	lxr := lexis.Lexer{}
	lxr.Add("Simply add 42 (hex) and 10 (bin) and you will see the result is 68.")

	Execute(&lxr.Lexemes)

	test := tests.Test[lexis.Lexeme]{
		T: t,
		Expected: []lexis.Lexeme{
			{Content: "Simply", Kind: lexis.WORD_L},
			{Content: "add", Kind: lexis.WORD_L},
			{Content: "66", Kind: lexis.WORD_L},
			{Content: "and", Kind: lexis.CONJUCTION_L},
			{Content: "2", Kind: lexis.WORD_L},
			{Content: "and", Kind: lexis.CONJUCTION_L},
			{Content: "you", Kind: lexis.WORD_L},
			{Content: "will", Kind: lexis.WORD_L},
			{Content: "see", Kind: lexis.WORD_L},
			{Content: "the", Kind: lexis.ARTICLE_L},
			{Content: "result", Kind: lexis.WORD_L},
			{Content: "is", Kind: lexis.WORD_L},
			{Content: "68", Kind: lexis.WORD_L},
			{Content: ".", Kind: lexis.PWORD_PUNCT_L},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}

func TestSample3(t *testing.T) {
	lxr := lexis.Lexer{}
	lxr.Add("There is no greater agony than bearing a untold story inside you.")

	Execute(&lxr.Lexemes)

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
			{Content: "a", Kind: lexis.ARTICLE_L},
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

func TestSample4andAnother(t *testing.T) {
	lxr := lexis.Lexer{}
	lxr.Add("Punctuation tests are ... kinda boring ,what do you think ?")
	lxr.Add("I am exactly how they describe me: ' awesome '.")
	lxr.Add("As Elton John said:'I am the most well-known homosexual in the world '")

	Execute(&lxr.Lexemes)

	test := tests.Test[lexis.Lexeme]{
		T: t,
		Expected: []lexis.Lexeme{
			{Content: "Punctuation", Kind: lexis.WORD_L},
			{Content: "tests", Kind: lexis.WORD_L},
			{Content: "are", Kind: lexis.WORD_L},
			{Content: ".", Kind: lexis.PWORD_PUNCT_L},
			{Content: ".", Kind: lexis.PWORD_PUNCT_L},
			{Content: ".", Kind: lexis.PWORD_PUNCT_L},
			{Content: "kinda", Kind: lexis.WORD_L},
			{Content: "boring", Kind: lexis.WORD_L},
			{Content: ",", Kind: lexis.PWORD_PUNCT_L},
			{Content: "what", Kind: lexis.WORD_L},
			{Content: "do", Kind: lexis.WORD_L},
			{Content: "you", Kind: lexis.WORD_L},
			{Content: "think", Kind: lexis.WORD_L},
			{Content: "?", Kind: lexis.PWORD_PUNCT_L},
			{Content: "I", Kind: lexis.WORD_L},
			{Content: "am", Kind: lexis.WORD_L},
			{Content: "exactly", Kind: lexis.WORD_L},
			{Content: "how", Kind: lexis.WORD_L},
			{Content: "they", Kind: lexis.WORD_L},
			{Content: "describe", Kind: lexis.WORD_L},
			{Content: "me", Kind: lexis.WORD_L},
			{Content: ":", Kind: lexis.PWORD_PUNCT_L},
			{Content: "'", Kind: lexis.NWORD_PUNCT_L},
			{Content: "awesome", Kind: lexis.WORD_L},
			{Content: "'", Kind: lexis.PWORD_PUNCT_L},
			{Content: ".", Kind: lexis.PWORD_PUNCT_L},
			{Content: "As", Kind: lexis.WORD_L},
			{Content: "Elton", Kind: lexis.WORD_L},
			{Content: "John", Kind: lexis.WORD_L},
			{Content: "said", Kind: lexis.WORD_L},
			{Content: ":", Kind: lexis.PWORD_PUNCT_L},
			{Content: "'", Kind: lexis.NWORD_PUNCT_L},
			{Content: "I", Kind: lexis.WORD_L},
			{Content: "am", Kind: lexis.WORD_L},
			{Content: "the", Kind: lexis.ARTICLE_L},
			{Content: "most", Kind: lexis.WORD_L},
			{Content: "well-known", Kind: lexis.WORD_L},
			{Content: "homosexual", Kind: lexis.WORD_L},
			{Content: "in", Kind: lexis.WORD_L},
			{Content: "the", Kind: lexis.ARTICLE_L},
			{Content: "world", Kind: lexis.WORD_L},
			{Content: "'", Kind: lexis.PWORD_PUNCT_L},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}

func TestSample5(t *testing.T) {
	lxr := lexis.Lexer{}
	lxr.Add("call an (people(up,20)) FOR (low, 100) real(cap, 2) TEST")

	Execute(&lxr.Lexemes)

	test := tests.Test[lexis.Lexeme]{
		T: t,
		Expected: []lexis.Lexeme{
			{Content: "call", Kind: lexis.WORD_L},
			{Content: "an", Kind: lexis.ARTICLE_L},
			{Content: "(", Kind: lexis.NWORD_PUNCT_L},
			{Content: "people", Kind: lexis.WORD_L},
			{Content: ")", Kind: lexis.PWORD_PUNCT_L},
			{Content: "For", Kind: lexis.WORD_L},
			{Content: "Real", Kind: lexis.WORD_L},
			{Content: "TEST", Kind: lexis.WORD_L},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}

func TestAndConjuctionWord(t *testing.T) {
	lxr := lexis.Lexer{}
	lxr.Add("a and b")

	Execute(&lxr.Lexemes)

	test := tests.Test[lexis.Lexeme]{
		T: t,
		Expected: []lexis.Lexeme{
			{Content: "a", Kind: lexis.WORD_L},
			{Content: "and", Kind: lexis.CONJUCTION_L},
			{Content: "b", Kind: lexis.WORD_L},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}

func TestModLimitOverflow(t *testing.T) {
	lxr := lexis.Lexer{}
	lxr.Add("ONE, ONE, THREE... (low, 9999999999999999999)")

	Execute(&lxr.Lexemes)

	test := tests.Test[lexis.Lexeme]{
		T: t,
		Expected: []lexis.Lexeme{
			{Content: "ONE", Kind: lexis.WORD_L},
			{Content: ",", Kind: lexis.PWORD_PUNCT_L},
			{Content: "ONE", Kind: lexis.WORD_L},
			{Content: ",", Kind: lexis.PWORD_PUNCT_L},
			{Content: "THREE", Kind: lexis.WORD_L},
			{Content: ".", Kind: lexis.PWORD_PUNCT_L},
			{Content: ".", Kind: lexis.PWORD_PUNCT_L},
			{Content: ".", Kind: lexis.PWORD_PUNCT_L},
			{Content: "(", Kind: lexis.NWORD_PUNCT_L},
			{Content: "low", Kind: lexis.WORD_L},
			{Content: ",", Kind: lexis.PWORD_PUNCT_L},
			{Content: "9999999999999999999", Kind: lexis.WORD_L},
			{Content: ")", Kind: lexis.PWORD_PUNCT_L},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}

func TestModStack(t *testing.T) {
	lxr := lexis.Lexer{}
	lxr.Add("ready (cap, 0) (up, 99) (cap, 1)")

	Execute(&lxr.Lexemes)

	test := tests.Test[lexis.Lexeme]{
		T: t,
		Expected: []lexis.Lexeme{
			{Content: "Ready", Kind: lexis.WORD_L},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}

func TestModStackWithSyntaxErr(t *testing.T) {
	lxr := lexis.Lexer{}
	lxr.Add("Ready (cap, -0) (low, 99) (cap, 20)")

	Execute(&lxr.Lexemes)

	test := tests.Test[lexis.Lexeme]{
		T: t,
		Expected: []lexis.Lexeme{
			{Content: "Ready", Kind: lexis.WORD_L},
			{Content: "(", Kind: lexis.NWORD_PUNCT_L},
			{Content: "Cap", Kind: lexis.WORD_L},
			{Content: ",", Kind: lexis.PWORD_PUNCT_L},
			{Content: "-0", Kind: lexis.WORD_L},
			{Content: ")", Kind: lexis.PWORD_PUNCT_L},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}

func TestModifierLikeCase(t *testing.T) {
	lxr := lexis.Lexer{}
	lxr.Add("(spaces in \"i(up)’ m\" after editing is normal thing)")

	Execute(&lxr.Lexemes)

	test := tests.Test[lexis.Lexeme]{
		T: t,
		Expected: []lexis.Lexeme{
			{Content: "(", Kind: lexis.NWORD_PUNCT_L},
			{Content: "spaces", Kind: lexis.WORD_L},
			{Content: "in", Kind: lexis.WORD_L},
			{Content: "\"", Kind: lexis.NWORD_PUNCT_L},
			{Content: "I", Kind: lexis.WORD_L},
			{Content: "’", Kind: lexis.WORD_L},
			{Content: "m", Kind: lexis.WORD_L},
			{Content: "\"", Kind: lexis.PWORD_PUNCT_L},
			{Content: "after", Kind: lexis.WORD_L},
			{Content: "editing", Kind: lexis.WORD_L},
			{Content: "is", Kind: lexis.WORD_L},
			{Content: "normal", Kind: lexis.WORD_L},
			{Content: "thing", Kind: lexis.WORD_L},
			{Content: ")", Kind: lexis.PWORD_PUNCT_L},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}
