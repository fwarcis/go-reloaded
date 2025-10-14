package lexis

import (
	"fmt"
	"testing"

	"go-reloaded/pkg/collections"
	"go-reloaded/pkg/tests"
)

func TestSingleArticleAndWords(t *testing.T) {
	lxr := Lexer{}
	lxr.Add("a")
	lxr.Add("word")
	lxr.Add("single")
	lxr.Add("YAS")

	test := tests.Test[Lexeme]{
		T: t,
		Expected: []Lexeme{
			{Content: "a", Kind: ARTICLE_L},
			{Content: "word", Kind: WORD_L},
			{Content: "single", Kind: WORD_L},
			{Content: "YAS", Kind: WORD_L},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}

func TestSpaces(t *testing.T) {
	lxr := Lexer{}
	lxr.Add("")
	lxr.Add("    ")
	lxr.Add("\t\n\r")
	lxr.Add("    \t \n \r   \r\n   \n\r  \n\n\t \t\n \r\n           \t\n\r\t\n\r\n \n\n\t \n\r    ")

	test := tests.Test[Lexeme]{
		T:        t,
		Expected: []Lexeme{},
		Got:      lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}

func TestWordsWithSpaces(t *testing.T) {
	lxr := Lexer{}
	lxr.Add("  \t \n \r fads\r\n f4freg5\n 54654\n\t gfds\t\n g45\r\n gdfh56\t\n\rf34gg5trgdfh56\t\n\r\nfasd\nf\n\t3f4gt \n\r")

	test := tests.Test[Lexeme]{
		T: t,
		Expected: []Lexeme{
			{Content: "fads", Kind: WORD_L},
			{Content: "f4freg5", Kind: WORD_L},
			{Content: "54654", Kind: WORD_L},
			{Content: "gfds", Kind: WORD_L},
			{Content: "g45", Kind: WORD_L},
			{Content: "gdfh56", Kind: WORD_L},
			{Content: "f34gg5trgdfh56", Kind: WORD_L},
			{Content: "fasd", Kind: WORD_L},
			{Content: "f", Kind: WORD_L},
			{Content: "3f4gt", Kind: WORD_L},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}

func TestSentensesWithSingleQuotes(t *testing.T) {
	lxr := Lexer{}
	lxr.Add("I am exactly how they describe me: ' awesome '.")
	lxr.Add("As Elton John said:'I am the most well-known homosexual in the world '")

	test := tests.Test[Lexeme]{
		T: t,
		Expected: []Lexeme{
			{Content: "I", Kind: WORD_L},
			{Content: "am", Kind: WORD_L},
			{Content: "exactly", Kind: WORD_L},
			{Content: "how", Kind: WORD_L},
			{Content: "they", Kind: WORD_L},
			{Content: "describe", Kind: WORD_L},
			{Content: "me", Kind: WORD_L},
			{Content: ":", Kind: PWORD_PUNCT_L},
			{Content: "'", Kind: NWORD_PUNCT_L},
			{Content: "awesome", Kind: WORD_L},
			{Content: "'", Kind: PWORD_PUNCT_L},
			{Content: ".", Kind: PWORD_PUNCT_L},
			{Content: "As", Kind: WORD_L},
			{Content: "Elton", Kind: WORD_L},
			{Content: "John", Kind: WORD_L},
			{Content: "said", Kind: WORD_L},
			{Content: ":", Kind: PWORD_PUNCT_L},
			{Content: "'", Kind: NWORD_PUNCT_L},
			{Content: "I", Kind: WORD_L},
			{Content: "am", Kind: WORD_L},
			{Content: "the", Kind: ARTICLE_L},
			{Content: "most", Kind: WORD_L},
			{Content: "well-known", Kind: WORD_L},
			{Content: "homosexual", Kind: WORD_L},
			{Content: "in", Kind: WORD_L},
			{Content: "the", Kind: ARTICLE_L},
			{Content: "world", Kind: WORD_L},
			{Content: "'", Kind: PWORD_PUNCT_L},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}

func TestArticleAndWordsWithPunctuationsAndSpaces(t *testing.T) {
	lxr := Lexer{}
	lxr.Add("   a abc Abc ABC a. abc. Abc. ABC. a.c A.c a.C A.C a,c A,c a,C A,C ab.de Ab.de ab.De aB.de aB.De AB.DE    ")

	test := tests.Test[Lexeme]{
		T: t,
		Expected: []Lexeme{
			{Content: "a", Kind: ARTICLE_L},
			{Content: "abc", Kind: WORD_L},
			{Content: "Abc", Kind: WORD_L},
			{Content: "ABC", Kind: WORD_L},
			{Content: "a", Kind: ARTICLE_L},
			{Content: ".", Kind: PWORD_PUNCT_L},
			{Content: "abc", Kind: WORD_L},
			{Content: ".", Kind: PWORD_PUNCT_L},
			{Content: "Abc", Kind: WORD_L},
			{Content: ".", Kind: PWORD_PUNCT_L},
			{Content: "ABC", Kind: WORD_L},
			{Content: ".", Kind: PWORD_PUNCT_L},
			{Content: "a", Kind: ARTICLE_L},
			{Content: ".", Kind: PWORD_PUNCT_L},
			{Content: "c", Kind: WORD_L},
			{Content: "A", Kind: ARTICLE_L},
			{Content: ".", Kind: PWORD_PUNCT_L},
			{Content: "c", Kind: WORD_L},
			{Content: "a", Kind: ARTICLE_L},
			{Content: ".", Kind: PWORD_PUNCT_L},
			{Content: "C", Kind: WORD_L},
			{Content: "A", Kind: ARTICLE_L},
			{Content: ".", Kind: PWORD_PUNCT_L},
			{Content: "C", Kind: WORD_L},
			{Content: "a", Kind: ARTICLE_L},
			{Content: ",", Kind: PWORD_PUNCT_L},
			{Content: "c", Kind: WORD_L},
			{Content: "A", Kind: ARTICLE_L},
			{Content: ",", Kind: PWORD_PUNCT_L},
			{Content: "c", Kind: WORD_L},
			{Content: "a", Kind: ARTICLE_L},
			{Content: ",", Kind: PWORD_PUNCT_L},
			{Content: "C", Kind: WORD_L},
			{Content: "A", Kind: ARTICLE_L},
			{Content: ",", Kind: PWORD_PUNCT_L},
			{Content: "C", Kind: WORD_L},
			{Content: "ab", Kind: WORD_L},
			{Content: ".", Kind: PWORD_PUNCT_L},
			{Content: "de", Kind: WORD_L},
			{Content: "Ab", Kind: WORD_L},
			{Content: ".", Kind: PWORD_PUNCT_L},
			{Content: "de", Kind: WORD_L},
			{Content: "ab", Kind: WORD_L}, // !!!!
			{Content: ".", Kind: PWORD_PUNCT_L},
			{Content: "De", Kind: WORD_L},
			{Content: "aB", Kind: WORD_L},
			{Content: ".", Kind: PWORD_PUNCT_L},
			{Content: "de", Kind: WORD_L},
			{Content: "aB", Kind: WORD_L},
			{Content: ".", Kind: PWORD_PUNCT_L},
			{Content: "De", Kind: WORD_L},
			{Content: "AB", Kind: WORD_L},
			{Content: ".", Kind: PWORD_PUNCT_L},
			{Content: "DE", Kind: WORD_L},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}

func TestModifiersWithoutNumber(t *testing.T) {
	lxr := Lexer{}
	lxr.Add("(hex) (low) (bin) (up) (cap)")

	test := tests.Test[Lexeme]{
		T: t,
		Expected: []Lexeme{
			{Content: "(hex)", Kind: MOD_L, Modifier: Modifier{Kind: HEX, ToTurn: 1}},
			{Content: "(low)", Kind: MOD_L, Modifier: Modifier{Kind: LOW, ToTurn: 1}},
			{Content: "(bin)", Kind: MOD_L, Modifier: Modifier{Kind: BIN, ToTurn: 1}},
			{Content: "(up)", Kind: MOD_L, Modifier: Modifier{Kind: UP, ToTurn: 1}},
			{Content: "(cap)", Kind: MOD_L, Modifier: Modifier{Kind: CAP, ToTurn: 1}},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}

func TestModifiersWithNumber(t *testing.T) {
	lxr := Lexer{}
	expected := collections.NewCollection[Lexeme]()
	nums := []uint{0, 1, 2, 3, 10, 11, 123}

	for _, kind := range _MODS.Elements {
		for _, n := range nums {
			content := fmt.Sprintf("(%s,%d)", kind, n)
			expected.Append(Lexeme{
				Content: content,
				Kind:    MOD_L,
				Modifier: Modifier{
					Kind:   kind,
					ToTurn: n,
				},
			})
			lxr.Add(content)
		}
	}

	test := tests.Test[Lexeme]{
		T:        t,
		Expected: expected.Elements,
		Got:      lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}

func TestWordsWithModifiers(t *testing.T) {
	lxr := Lexer{}
	lxr.Add("came(cap, 234)thing (Hex, 234) also (low, 234)Helping  lemon squad (cap)portable  acid cozy(cap) (lOW)")
	lxr.Add("(cap, old ( low) kill (low, iloveanime (It, New cap, carrot cap,) up) Up,) (Up) (low, (low, (hex, ) (hex, s) Marketable(hex)")

	test := tests.Test[Lexeme]{
		T: t,
		Expected: []Lexeme{
			{Content: "came", Kind: WORD_L},
			{Content: "(cap,234)", Kind: MOD_L, Modifier: Modifier{Kind: CAP, ToTurn: 234}},
			{Content: "thing", Kind: WORD_L},
			{Content: "(Hex,234)", Kind: MOD_L, Modifier: Modifier{Kind: HEX, ToTurn: 234}},
			{Content: "also", Kind: WORD_L},
			{Content: "(low,234)", Kind: MOD_L, Modifier: Modifier{Kind: LOW, ToTurn: 234}},
			{Content: "Helping", Kind: WORD_L},
			{Content: "lemon", Kind: WORD_L},
			{Content: "squad", Kind: WORD_L},
			{Content: "(cap)", Kind: MOD_L, Modifier: Modifier{Kind: CAP, ToTurn: 1}},
			{Content: "portable", Kind: WORD_L},
			{Content: "acid", Kind: WORD_L},
			{Content: "cozy", Kind: WORD_L},
			{Content: "(cap)", Kind: MOD_L, Modifier: Modifier{Kind: CAP, ToTurn: 1}},
			{Content: "(lOW)", Kind: MOD_L, Modifier: Modifier{Kind: LOW, ToTurn: 1}},
			{Content: "(", Kind: NWORD_PUNCT_L},
			{Content: "cap", Kind: WORD_L},
			{Content: ",", Kind: PWORD_PUNCT_L},
			{Content: "old", Kind: WORD_L},
			{Content: "(low)", Kind: MOD_L, Modifier: Modifier{Kind: LOW, ToTurn: 1}},
			{Content: "kill", Kind: WORD_L},
			{Content: "(", Kind: NWORD_PUNCT_L},
			{Content: "low", Kind: WORD_L},
			{Content: ",", Kind: PWORD_PUNCT_L},
			{Content: "iloveanime", Kind: WORD_L},
			{Content: "(", Kind: NWORD_PUNCT_L},
			{Content: "It", Kind: WORD_L},
			{Content: ",", Kind: PWORD_PUNCT_L},
			{Content: "New", Kind: WORD_L},
			{Content: "cap", Kind: WORD_L},
			{Content: ",", Kind: PWORD_PUNCT_L},
			{Content: "carrot", Kind: WORD_L},
			{Content: "cap", Kind: WORD_L},
			{Content: ",", Kind: PWORD_PUNCT_L},
			{Content: ")", Kind: PWORD_PUNCT_L},
			{Content: "up", Kind: WORD_L},
			{Content: ")", Kind: PWORD_PUNCT_L},
			{Content: "Up", Kind: WORD_L},
			{Content: ",", Kind: PWORD_PUNCT_L},
			{Content: ")", Kind: PWORD_PUNCT_L},
			{Content: "(Up)", Kind: MOD_L, Modifier: Modifier{Kind: UP, ToTurn: 1}},
			{Content: "(", Kind: NWORD_PUNCT_L},
			{Content: "low", Kind: WORD_L},
			{Content: ",", Kind: PWORD_PUNCT_L},
			{Content: "(", Kind: NWORD_PUNCT_L},
			{Content: "low", Kind: WORD_L},
			{Content: ",", Kind: PWORD_PUNCT_L},
			{Content: "(", Kind: NWORD_PUNCT_L},
			{Content: "hex", Kind: WORD_L},
			{Content: ",", Kind: PWORD_PUNCT_L},
			{Content: ")", Kind: PWORD_PUNCT_L},
			{Content: "(", Kind: NWORD_PUNCT_L},
			{Content: "hex", Kind: WORD_L},
			{Content: ",", Kind: PWORD_PUNCT_L},
			{Content: "s", Kind: WORD_L},
			{Content: ")", Kind: PWORD_PUNCT_L},
			{Content: "Marketable", Kind: WORD_L},
			{Content: "(hex)", Kind: MOD_L, Modifier: Modifier{Kind: HEX, ToTurn: 1}},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}

func TestSample10(t *testing.T) {
	lxr := Lexer{}
	lxr.Add("a APPLE a APPLE")

	test := tests.Test[Lexeme]{
		T: t,
		Expected: []Lexeme{
			{Content: "a", Kind: ARTICLE_L},
			{Content: "APPLE", Kind: WORD_L},
			{Content: "a", Kind: ARTICLE_L},
			{Content: "APPLE", Kind: WORD_L},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}

func TestSample11(t *testing.T) {
	lxr := Lexer{}
	lxr.Add("A APPLE AN APPLE")

	test := tests.Test[Lexeme]{
		T: t,
		Expected: []Lexeme{
			{Content: "A", Kind: ARTICLE_L},
			{Content: "APPLE", Kind: WORD_L},
			{Content: "AN", Kind: ARTICLE_L},
			{Content: "APPLE", Kind: WORD_L},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}

func TestSample12(t *testing.T) {
	lxr := Lexer{}
	lxr.Add("An cat A cat")

	test := tests.Test[Lexeme]{
		T: t,
		Expected: []Lexeme{
			{Content: "An", Kind: ARTICLE_L},
			{Content: "cat", Kind: WORD_L},
			{Content: "A", Kind: ARTICLE_L},
			{Content: "cat", Kind: WORD_L},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}

func TestSample13(t *testing.T) {
	lxr := Lexer{}
	lxr.Add("aN CAT a CAT")

	test := tests.Test[Lexeme]{
		T: t,
		Expected: []Lexeme{
			{Content: "aN", Kind: ARTICLE_L},
			{Content: "CAT", Kind: WORD_L},
			{Content: "a", Kind: ARTICLE_L},
			{Content: "CAT", Kind: WORD_L},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}

func TestSample14(t *testing.T) {
	lxr := Lexer{}
	lxr.Add("AN CAT A CAT")

	test := tests.Test[Lexeme]{
		T: t,
		Expected: []Lexeme{
			{Content: "AN", Kind: ARTICLE_L},
			{Content: "CAT", Kind: WORD_L},
			{Content: "A", Kind: ARTICLE_L},
			{Content: "CAT", Kind: WORD_L},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}

func TestModLimitOverflow(t *testing.T) {
	lxr := Lexer{}
	lxr.Add("ONE, ONE, THREE... (low, 9999999999999999999)")

	test := tests.Test[Lexeme]{
		T: t,
		Expected: []Lexeme{
			{Content: "ONE", Kind: WORD_L},
			{Content: ",", Kind: PWORD_PUNCT_L},
			{Content: "ONE", Kind: WORD_L},
			{Content: ",", Kind: PWORD_PUNCT_L},
			{Content: "THREE", Kind: WORD_L},
			{Content: ".", Kind: PWORD_PUNCT_L},
			{Content: ".", Kind: PWORD_PUNCT_L},
			{Content: ".", Kind: PWORD_PUNCT_L},
			{Content: "(", Kind: NWORD_PUNCT_L},
			{Content: "low", Kind: WORD_L},
			{Content: ",", Kind: PWORD_PUNCT_L},
			{Content: "9999999999999999999", Kind: WORD_L},
			{Content: ")", Kind: PWORD_PUNCT_L},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}

func TestModNegativeNum(t *testing.T) {
	lxr := Lexer{}
	lxr.Add("ONE, ONE, THREE... (low, -9999999999999999999)")

	test := tests.Test[Lexeme]{
		T: t,
		Expected: []Lexeme{
			{Content: "ONE", Kind: WORD_L},
			{Content: ",", Kind: PWORD_PUNCT_L},
			{Content: "ONE", Kind: WORD_L},
			{Content: ",", Kind: PWORD_PUNCT_L},
			{Content: "THREE", Kind: WORD_L},
			{Content: ".", Kind: PWORD_PUNCT_L},
			{Content: ".", Kind: PWORD_PUNCT_L},
			{Content: ".", Kind: PWORD_PUNCT_L},
			{Content: "(", Kind: NWORD_PUNCT_L},
			{Content: "low", Kind: WORD_L},
			{Content: ",", Kind: PWORD_PUNCT_L},
			{Content: "-9999999999999999999", Kind: WORD_L},
			{Content: ")", Kind: PWORD_PUNCT_L},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}

func TestModZeroNums(t *testing.T) {
	lxr := Lexer{}
	lxr.Add("ONE, ONE, THREE... (low, 00000)")

	test := tests.Test[Lexeme]{
		T: t,
		Expected: []Lexeme{
			{Content: "ONE", Kind: WORD_L},
			{Content: ",", Kind: PWORD_PUNCT_L},
			{Content: "ONE", Kind: WORD_L},
			{Content: ",", Kind: PWORD_PUNCT_L},
			{Content: "THREE", Kind: WORD_L},
			{Content: ".", Kind: PWORD_PUNCT_L},
			{Content: ".", Kind: PWORD_PUNCT_L},
			{Content: ".", Kind: PWORD_PUNCT_L},
			{Content: "(low,00000)", Kind: MOD_L, Modifier: Modifier{Kind: LOW, ToTurn: 0}},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}

func TestHexInvalidOperand(t *testing.T) {
	lxr := Lexer{}
	lxr.Add("abg(hex)")

	test := tests.Test[Lexeme]{
		T: t,
		Expected: []Lexeme{
			{Content: "abg", Kind: WORD_L},
			{Content: "(hex)", Kind: MOD_L, Modifier: Modifier{Kind: HEX, ToTurn: 1}},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}

func TestAndHelperWord(t *testing.T) {
	lxr := Lexer{}
	lxr.Add("a and b")

	test := tests.Test[Lexeme]{
		T: t,
		Expected: []Lexeme{
			{Content: "a", Kind: ARTICLE_L},
			{Content: "and", Kind: CONJUCTION_L},
			{Content: "b", Kind: WORD_L},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}

func TestModifierLikeCase(t *testing.T) {
	lxr := Lexer{}
	lxr.Add("(spaces in \"i(up)’ m\" after editing is normal thing)")

	test := tests.Test[Lexeme]{
		T: t,
		Expected: []Lexeme{
			{Content: "(", Kind: NWORD_PUNCT_L},
			{Content: "spaces", Kind: WORD_L},
			{Content: "in", Kind: WORD_L},
			{Content: "\"", Kind: NWORD_PUNCT_L},
			{Content: "i", Kind: WORD_L},
			{Content: "(up)", Kind: MOD_L, Modifier: Modifier{Kind: UP, ToTurn: 1}},
			{Content: "’", Kind: WORD_L},
			{Content: "m", Kind: WORD_L},
			{Content: "\"", Kind: PWORD_PUNCT_L},
			{Content: "after", Kind: WORD_L},
			{Content: "editing", Kind: WORD_L},
			{Content: "is", Kind: WORD_L},
			{Content: "normal", Kind: WORD_L},
			{Content: "thing", Kind: WORD_L},
			{Content: ")", Kind: PWORD_PUNCT_L},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}

func TestModStack(t *testing.T) {
	lxr := Lexer{}
	lxr.Add("Ready (cap, 0) (up, 99) (cap, 1)")

	test := tests.Test[Lexeme]{
		T: t,
		Expected: []Lexeme{
			{Content: "Ready", Kind: WORD_L},
			{Content: "(cap,0)", Kind: MOD_L, Modifier: Modifier{Kind: CAP, ToTurn: 0}},
			{Content: "(up,99)", Kind: MOD_L, Modifier: Modifier{Kind: UP, ToTurn: 99}},
			{Content: "(cap,1)", Kind: MOD_L, Modifier: Modifier{Kind: CAP, ToTurn: 1}},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}

func TestModStackWithSyntaxError(t *testing.T) {
	lxr := Lexer{}
	lxr.Add("Ready (cap, -0) (low, 99) (cap, 20)")

	test := tests.Test[Lexeme]{
		T: t,
		Expected: []Lexeme{
			{Content: "Ready", Kind: WORD_L},
			{Content: "(", Kind: NWORD_PUNCT_L},
			{Content: "cap", Kind: WORD_L},
			{Content: ",", Kind: PWORD_PUNCT_L},
			{Content: "-0", Kind: WORD_L},
			{Content: ")", Kind: PWORD_PUNCT_L},
			{Content: "(low,99)", Kind: MOD_L, Modifier: Modifier{Kind: LOW, ToTurn: 99}},
			{Content: "(cap,20)", Kind: MOD_L, Modifier: Modifier{Kind: CAP, ToTurn: 20}},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}

func TestQuotes(t *testing.T) {
	lxr := Lexer{}
	lxr.Add("She said:\"Instructions just says:'a...AA  A A A   A    !!   ?!'...\".")

	test := tests.Test[Lexeme]{
		T: t,
		Expected: []Lexeme{
			{Content: "She", Kind: WORD_L},
			{Content: "said", Kind: WORD_L},
			{Content: ":", Kind: PWORD_PUNCT_L},
			{Content: "\"", Kind: NWORD_PUNCT_L},
			{Content: "Instructions", Kind: WORD_L},
			{Content: "just", Kind: WORD_L},
			{Content: "says", Kind: WORD_L},
			{Content: ":", Kind: PWORD_PUNCT_L},
			{Content: "'", Kind: NWORD_PUNCT_L},
			{Content: "a", Kind: ARTICLE_L},
			{Content: ".", Kind: PWORD_PUNCT_L},
			{Content: ".", Kind: PWORD_PUNCT_L},
			{Content: ".", Kind: PWORD_PUNCT_L},
			{Content: "AA", Kind: WORD_L},
			{Content: "A", Kind: ARTICLE_L},
			{Content: "A", Kind: ARTICLE_L},
			{Content: "A", Kind: ARTICLE_L},
			{Content: "A", Kind: ARTICLE_L},
			{Content: "!", Kind: PWORD_PUNCT_L},
			{Content: "!", Kind: PWORD_PUNCT_L},
			{Content: "?", Kind: PWORD_PUNCT_L},
			{Content: "!", Kind: PWORD_PUNCT_L},
			{Content: "'", Kind: PWORD_PUNCT_L},
			{Content: ".", Kind: PWORD_PUNCT_L},
			{Content: ".", Kind: PWORD_PUNCT_L},
			{Content: ".", Kind: PWORD_PUNCT_L},
			{Content: "\"", Kind: PWORD_PUNCT_L},
			{Content: ".", Kind: PWORD_PUNCT_L},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}
