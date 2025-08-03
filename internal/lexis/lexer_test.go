package lexis

import (
	"fmt"
	"testing"
)

func TestSpaces(t *testing.T) {
	lxr := Lexer{}
	expected := []Lexeme{
		{Content: "fads"},
		{Content: "f4freg5"},
		{Content: "54654"},
		{Content: "gfds"},
		{Content: "g45"},
		{Content: "gdfh56"},
		{Content: "rf34gg5trgdfh56"},
		{Content: "nfasd"},
		{Content: "f"},
		{Content: "t3f4gt"},
	}

	lxr.Add("  \t \n \r fads\r\n f4freg5\n 54654\n\t gfds\t\n g45\r\n gdfh56\t\n\rf34gg5trgdfh56\t\n\r\nfasd\nf\n\t3f4gt \n\r")

	if !lxr.Lexemes.Equal(expected) {
		t.Errorf("Expected %v, got %v", expected, lxr.Lexemes.Elements)
	}
}

func TestWithoutModifiers(t *testing.T) {
	lxr := Lexer{}
	expected := []Lexeme{
		{Content: "fads"},
	}

	lxr.Add("   a abc Abc ABC a. abc. Abc. ABC. a.c A.c a.C A.C a,c A,c a,C A,C ab.de Ab.de ab.De aB.de aB.De AB.DE    ")

	if !lxr.Lexemes.Equal(expected) {
	}
}

func TestModifiers(t *testing.T) {
	lxr := Lexer{}
	nums := []int{0, 1, 2, 3, 10, 11, 123}

	for _, kind := range _KINDS.Elements {
		for _, n := range nums {
			text := fmt.Sprintf("(%s, %d)", kind, n)
			lxr.Add(text)
		}
	}
}
