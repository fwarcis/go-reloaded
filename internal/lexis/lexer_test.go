package lexis

import (
	"fmt"
	"testing"

	"go-reloaded/pkg/collections"
	"go-reloaded/pkg/tests"
)

func TestSingleWords(t *testing.T) {
	lxr := Lexer{}
	lxr.Add("a")
	lxr.Add("word")
	lxr.Add("single")
	lxr.Add("YAS")

	test := tests.Test[Lexeme]{
		T: t,
		Expected: []Lexeme{
			{Content: "a"},
			{Content: "word"},
			{Content: "single"},
			{Content: "YAS"},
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
	lxr.Add("\t \n \r   \r\n   \n\r  \n\n\t \t\n \r\n           \t\n\r\t\n\r\n \n\n\t \n\r")
	lxr.Add("\t \n \r   \r\n   \n\r  \n\n\t \t\n \r\n           \t\n\r\t\n\r\n \n\n\t \n\r     ")
	lxr.Add("    \t \n \r   \r\n   \n\r  \n\n\t \t\n \r\n           \t\n\r\t\n\r\n \n\n\t \n\r")
	lxr.Add(" \t \n \r   \r\n   \n\r  \n\n\t \t\n \r\n           \t\n\r\t\n\r\n \n\n\t \n\r ")
	lxr.Add("\t \n \r   \r\n   \n\r  \n\n\t \t\n \r\n           \t\n\r\t\n\r\n \n\n\t \n\r")

	test := tests.Test[Lexeme]{
		T:        t,
		Expected: []Lexeme{},
		Got:      lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}

func TestWordsWithWhitespaces(t *testing.T) {
	lxr := Lexer{}
	lxr.Add("   a abc Abc ABC a. abc. Abc. ABC. a.c A.c a.C A.C a,c A,c a,C A,C ab.de Ab.de ab.De aB.de aB.De AB.DE    ")

	test := tests.Test[Lexeme]{
		T: t,
		Expected: []Lexeme{
			{Content: "a"},
			{Content: "abc"},
			{Content: "Abc"},
			{Content: "ABC"},
			{Content: "a."},
			{Content: "abc."},
			{Content: "Abc."},
			{Content: "ABC."},
			{Content: "a.c"},
			{Content: "A.c"},
			{Content: "a.C"},
			{Content: "A.C"},
			{Content: "a,c"},
			{Content: "A,c"},
			{Content: "a,C"},
			{Content: "A,C"},
			{Content: "ab.de"},
			{Content: "Ab.de"},
			{Content: "ab.De"},
			{Content: "aB.de"},
			{Content: "aB.De"},
			{Content: "AB.DE"},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}

func TestWordsWithSpaces(t *testing.T) {
	lxr := Lexer{}
	lxr.Add("  \t \n \r fads\r\n f4freg5\n 54654\n\t gfds\t\n g45\r\n gdfh56\t\n\rf34gg5trgdfh56\t\n\r\nfasd\nf\n\t3f4gt \n\r")

	test := tests.Test[Lexeme]{
		T: t,
		Expected: []Lexeme{
			{Content: "fads"},
			{Content: "f4freg5"},
			{Content: "54654"},
			{Content: "gfds"},
			{Content: "g45"},
			{Content: "gdfh56"},
			{Content: "f34gg5trgdfh56"},
			{Content: "fasd"},
			{Content: "f"},
			{Content: "3f4gt"},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}

func TestModifiers(t *testing.T) {
	lxr := Lexer{}
	expected := collections.NewCollection[Lexeme]()
	nums := []int{0, 1, 2, 3, 10, 11, 123}

	for _, kind := range _KINDS.Elements {
		for _, n := range nums {
			text := fmt.Sprintf("(%s, %d)", kind, n)
			expected.Append(Lexeme{
				Content: text,
				Modifier: Modifier{
					Kind:   kind,
					ToTurn: n,
				},
			})
			lxr.Add(text)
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
	lxr.Add("fasdfsad(cap, 234)fasdf (hex,  234) fasdf (low, 234)fasdf  fadsf asdf (cap)fasdf  fas adsf(cap) (low)")

	test := tests.Test[Lexeme]{
		T: t,
		Expected: []Lexeme{
			{Content: "fasdfsad(cap,"},
			{Content: "234)fasdf"},
			{Content: "(hex,  234)", Modifier: Modifier{Kind: _HEX, ToTurn: 234}}, // !!!!!!!!!!!!! got: {(low, {low 0}}
			{Content: "fasdf"},
			{Content: "(low,"}, // !!!!!!!!!!!!! got: {(low, {low 0}}
			{Content: "234)fasdf"},
			{Content: "fasdf"},
			{Content: "asdf"},
			{Content: "(cap)fasdf"},
			{Content: "fas"},
			{Content: "adsf(cap)"},
			{Content: "(low)", Modifier: Modifier{Kind: _LOW, ToTurn: 1}},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}
