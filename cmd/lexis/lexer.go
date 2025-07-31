package lexis

import (
	"slices"
	"unicode"
)

type Lexer struct {
	Lexemes []Lexeme
}

func CreateLexer() Lexer {
	return Lexer{Lexemes: []Lexeme{}}
}

func (l *Lexer) Add(text string) {
	runes := []rune(text)
	lexeme := Lexeme{Content: ""}

	// for i, r := range runes {
	// 	if !isSeparator(r) {
	// 		lexeme.Content += string(r)
	// 	}

	// 	if isSeparator(r) || i == len(runes)-1 {
	// 		l.Lexemes = append(l.Lexemes, lexeme)
	// 		lexeme = Lexeme{Content: ""}
	// 	}
	// }

	expected := []string{LPAREN, NOT_CMD}
	indExpectedCmdRune := 0

	for _, r := range runes {
		if slices.Contains(expected, LPAREN) && r == '(' {
			lexeme.Content += LPAREN
			expected = []string{CAP}
		} else if slices.Contains(expected, CAP) && r == rune(CAP[indExpectedCmdRune]) && indExpectedCmdRune < len(CAP)-1 {
			indExpectedCmdRune++
		} else if slices.Contains(expected, CAP) && r == rune(CAP[indExpectedCmdRune]) && indExpectedCmdRune == len(CAP)-1 {
			lexeme.Content += CAP
			expected = []string{COMMA, RPAREN}
		} else if slices.Contains(expected, RPAREN) && r == ')' {
			lexeme.Content += RPAREN
			l.Lexemes = append(l.Lexemes, lexeme)
			return
		} else if slices.Contains(expected, COMMA) && r == ',' {
			lexeme.Content += COMMA
			expected = []string{SPACE}
		} else if slices.Contains(expected, SPACE) && r == ' ' {
			lexeme.Content += SPACE
			expected = []string{DIGIT}
		} else if slices.Contains(expected, NOT_CMD) && r == ' ' {
			lexeme.Content += SPACE
			expected = []string{DIGIT}
		} else if slices.Contains(expected, DIGIT) && unicode.IsDigit(r) {
			lexeme.Content += string(r)
			expected = []string{DIGIT, RPAREN}
		} else {
			return
		}
	}

	if []rune(lexeme.Content)[len([]rune(lexeme.Content))-1] != ')' {
		return
	}

	l.Lexemes = append(l.Lexemes, lexeme)
}

const (
	LPAREN  = "("
	RPAREN  = ")"
	COMMA   = ","
	SPACE   = " "
	NOT_CMD = ""
)

const (
	DIGIT = "INT"
	CAP   = "cap"
)
