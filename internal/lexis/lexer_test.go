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

	test := tests.Test[Lexeme]{
		T: t,
		Expected: []Lexeme{
			{Content: " "},
			{Content: " "},
			{Content: " "},
			{Content: " "},
			{Content: "\t"},
			{Content: "\n"},
			{Content: "\r"},
			{Content: " "},
			{Content: " "},
			{Content: " "},
			{Content: " "},
			{Content: "\t"},
			{Content: " "},
			{Content: "\n"},
			{Content: " "},
			{Content: "\r"},
			{Content: " "},
			{Content: " "},
			{Content: " "},
			{Content: "\r"},
			{Content: "\n"},
			{Content: " "},
			{Content: " "},
			{Content: " "},
			{Content: "\n"},
			{Content: "\r"},
			{Content: " "},
			{Content: " "},
			{Content: "\n"},
			{Content: "\n"},
			{Content: "\t"},
			{Content: " "},
			{Content: "\t"},
			{Content: "\n"},
			{Content: " "},
			{Content: "\r"},
			{Content: "\n"},
			{Content: " "},
			{Content: " "},
			{Content: " "},
			{Content: " "},
			{Content: " "},
			{Content: " "},
			{Content: " "},
			{Content: " "},
			{Content: " "},
			{Content: " "},
			{Content: " "},
			{Content: "\t"},
			{Content: "\n"},
			{Content: "\r"},
			{Content: "\t"},
			{Content: "\n"},
			{Content: "\r"},
			{Content: "\n"},
			{Content: " "},
			{Content: "\n"},
			{Content: "\n"},
			{Content: "\t"},
			{Content: " "},
			{Content: "\n"},
			{Content: "\r"},
			{Content: " "},
			{Content: " "},
			{Content: " "},
			{Content: " "},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}

func TestWordsWithWhitespaces(t *testing.T) {
	lxr := Lexer{}
	lxr.Add("   a abc Abc ABC a. abc. Abc. ABC. a.c A.c a.C A.C a,c A,c a,C A,C ab.de Ab.de ab.De aB.de aB.De AB.DE    ")

	test := tests.Test[Lexeme]{
		T: t,
		Expected: []Lexeme{
			{Content: " "},
			{Content: " "},
			{Content: " "},
			{Content: "a"},
			{Content: " "},
			{Content: "abc"},
			{Content: " "},
			{Content: "Abc"},
			{Content: " "},
			{Content: "ABC"},
			{Content: " "},
			{Content: "a"},
			{Content: "."},
			{Content: " "},
			{Content: "abc"},
			{Content: "."},
			{Content: " "},
			{Content: "Abc"},
			{Content: "."},
			{Content: " "},
			{Content: "ABC"},
			{Content: "."},
			{Content: " "},
			{Content: "a"},
			{Content: "."},
			{Content: "c"},
			{Content: " "},
			{Content: "A"},
			{Content: "."},
			{Content: "c"},
			{Content: " "},
			{Content: "a"},
			{Content: "."},
			{Content: "C"},
			{Content: " "},
			{Content: "A"},
			{Content: "."},
			{Content: "C"},
			{Content: " "},
			{Content: "a"},
			{Content: ","},
			{Content: "c"},
			{Content: " "},
			{Content: "A"},
			{Content: ","},
			{Content: "c"},
			{Content: " "},
			{Content: "a"},
			{Content: ","},
			{Content: "C"},
			{Content: " "},
			{Content: "A"},
			{Content: ","},
			{Content: "C"},
			{Content: " "},
			{Content: "ab"},
			{Content: "."},
			{Content: "de"},
			{Content: " "},
			{Content: "Ab"},
			{Content: "."},
			{Content: "de"},
			{Content: " "},
			{Content: "ab"},
			{Content: "."},
			{Content: "De"},
			{Content: " "},
			{Content: "aB"},
			{Content: "."},
			{Content: "de"},
			{Content: " "},
			{Content: "aB"},
			{Content: "."},
			{Content: "De"},
			{Content: " "},
			{Content: "AB"},
			{Content: "."},
			{Content: "DE"},
			{Content: " "},
			{Content: " "},
			{Content: " "},
			{Content: " "},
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
			{Content: " "},
			{Content: " "},
			{Content: "\t"},
			{Content: " "},
			{Content: "\n"},
			{Content: " "},
			{Content: "\r"},
			{Content: " "},
			{Content: "fads"},
			{Content: "\r"},
			{Content: "\n"},
			{Content: " "},
			{Content: "f4freg5"},
			{Content: "\n"},
			{Content: " "},
			{Content: "54654"},
			{Content: "\n"},
			{Content: "\t"},
			{Content: " "},
			{Content: "gfds"},
			{Content: "\t"},
			{Content: "\n"},
			{Content: " "},
			{Content: "g45"},
			{Content: "\r"},
			{Content: "\n"},
			{Content: " "},
			{Content: "gdfh56"},
			{Content: "\t"},
			{Content: "\n"},
			{Content: "\r"},
			{Content: "f34gg5trgdfh56"},
			{Content: "\t"},
			{Content: "\n"},
			{Content: "\r"},
			{Content: "\n"},
			{Content: "fasd"},
			{Content: "\n"},
			{Content: "f"},
			{Content: "\n"},
			{Content: "\t"},
			{Content: "3f4gt"},
			{Content: " "},
			{Content: "\n"},
			{Content: "\r"},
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
			{Content: "(hex)", Modifier: Modifier{Kind: _HEX, ToTurn: 1}},
			{Content: " "},
			{Content: "(low)", Modifier: Modifier{Kind: _LOW, ToTurn: 1}},
			{Content: " "},
			{Content: "(bin)", Modifier: Modifier{Kind: _BIN, ToTurn: 1}},
			{Content: " "},
			{Content: "(up)", Modifier: Modifier{Kind: _UP, ToTurn: 1}},
			{Content: " "},
			{Content: "(cap)", Modifier: Modifier{Kind: _CAP, ToTurn: 1}},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}

func TestModifiersWithNumber(t *testing.T) {
	lxr := Lexer{}
	expected := collections.NewCollection[Lexeme]()
	nums := []int{0, 1, 2, 3, 10, 11, 123}

	for _, kind := range _KINDS.Elements {
		for _, n := range nums {
			content := fmt.Sprintf("(%s, %d)", kind, n)
			expected.Append(Lexeme{
				Content: content,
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
	lxr.Add("fasdfsad(cap, 234)fasdf (hex, 234) fasdf (low, 234)fasdf  fadsf asdf (cap)fasdf  fas adsf(cap) (low)")
	lxr.Add("(cap, fdsaf (low) fdsf (low, fsadf (tes, fasd cap, fsad cap,) up) Up,) (Up) (low, (low, (hex, ) (hex, s) asdf(hex)")

	test := tests.Test[Lexeme]{
		T: t,
		Expected: []Lexeme{
			{Content: "fasdfsad(cap"},
			{Content: ","},
			{Content: " "},
			{Content: "234)fasdf"},
			{Content: " "},
			{Content: "(hex, 234)", Modifier: Modifier{Kind: _HEX, ToTurn: 234}},
			{Content: " "},
			{Content: "fasdf"},
			{Content: " "},
			{Content: "(low"}, // !!!!!!!!!!!!! got: {(low, {low 0}}
			{Content: ","},
			{Content: " "},
			{Content: "234)fasdf"},
			{Content: " "},
			{Content: " "},
			{Content: "fadsf"},
			{Content: " "},
			{Content: "asdf"},
			{Content: " "},
			{Content: "(cap)fasdf"},
			{Content: " "},
			{Content: " "},
			{Content: "fas"},
			{Content: " "},
			{Content: "adsf(cap)"},
			{Content: " "},
			{Content: "(low)", Modifier: Modifier{Kind: _LOW, ToTurn: 1}},
			{Content: "(cap"},
			{Content: ","},
			{Content: " "},
			{Content: "fdsaf"},
			{Content: " "},
			{Content: "(low)", Modifier: Modifier{Kind: _LOW, ToTurn: 1}},
			{Content: " "},
			{Content: "fdsf"},
			{Content: " "},
			{Content: "(low"}, // начало с low с параметрами
			{Content: ","},
			{Content: " "},
			{Content: "fsadf"},
			{Content: " "},
			{Content: "(tes"},
			{Content: ","},
			{Content: " "},
			{Content: "fasd"},
			{Content: " "},
			{Content: "cap"},
			{Content: ","},
			{Content: " "},
			{Content: "fsad"},
			{Content: " "},
			{Content: "cap"},
			{Content: ","},
			{Content: ")"}, //
			{Content: " "},
			{Content: "up)"},
			{Content: " "},
			{Content: "Up"},
			{Content: ","},
			{Content: ")"},
			{Content: " "},
			{Content: "(Up)"},
			{Content: " "},
			{Content: "(low"},
			{Content: ","},
			{Content: " "},
			{Content: "(low"},
			{Content: ","},
			{Content: " "},
			{Content: "(hex"},
			{Content: ","},
			{Content: " "},
			{Content: ")"},
			{Content: " "},
			{Content: "(hex"},
			{Content: ","},
			{Content: " "},
			{Content: "s)"},
			{Content: " "},
			{Content: "asdf(hex)"},
		},
		Got: lxr.Lexemes.Elements,
	}
	test.Check(lxr.Lexemes.Equal(test.Expected))
}
