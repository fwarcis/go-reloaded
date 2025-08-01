package lexis

import (
	"slices"
	"unicode"
)

type Lexer struct {
	Lexemes Lexemes
}

func (lxr *Lexer) Add(text string) {
	rawLexemes := lxr.separateBySpaceOrEOL(text)

	for i := 0; i < len(rawLexemes.Elements)-1; i++ {
		curLexeme := &rawLexemes.Elements[i]
		nextLexeme := rawLexemes.Elements[i+1]

		if isModifier(curLexeme.Content + nextLexeme.Content) {
			*curLexeme = Lexeme{Content: curLexeme.Content + nextLexeme.Content}
		}
	}

	lxr.Lexemes = rawLexemes
}

func (lxr *Lexer) separateBySpaceOrEOL(text string) Lexemes {
	runes := []rune(text)
	lexeme := Lexeme{Content: ""}
	lexemes := Lexemes{}

	for i, r := range runes {
		if !isSpaceOrEOL(r) {
			lexeme.Content += string(r)
		}

		if (isSpaceOrEOL(r) || isEnd(i, runes)) && lexeme.Content != "" {
			lexemes.Append(lexeme)
			lexeme = Lexeme{}
		}
	}

	return lexemes
}

func isModifier(content string) bool {
	expected := []string{"("}
	indExpectedCmdRune := 0

	for _, r := range runes {
		if slices.Contains(expected, LPAREN) && r == '(' {
			lexeme.Content += LPAREN
			expected = []string{CAP}
		} else if slices.Contains(expected, CAP) && r == rune(CAP[indExpectedCmdRune]) && indExpectedCmdRune < len(CAP)-1 {
			indExpectedCmdRune++
		} else if slices.Contains(expected, CAP) && r == rune(CAP[indExpectedCmdRune]) && indExpectedCmdRune == len(CAP)-1 {
			lexeme.Content += CAP
			expected = []string{COMMA}
		} else if slices.Contains(expected, COMMA) && r == ',' {
			lexeme.Content += COMMA
			expected = []string{SPACE}
		} else if slices.Contains(expected, SPACE) && r == ' ' {
			lexeme.Content += SPACE
			expected = []string{DIGIT}
		} else if slices.Contains(expected, DIGIT) && unicode.IsDigit(r) {
			lexeme.Content += string(r)
			expected = []string{DIGIT, RPAREN}
		} else if slices.Contains(expected, RPAREN) && r == ')' {
			lexeme.Content += RPAREN
			l.Lexemes = append(l.Lexemes, lexeme)
			return
		} else {
			return
		}
	}

	l.Lexemes = append(l.Lexemes, lexeme)
}

func isSpaceOrEOL(r rune) bool {
	return r == ' ' || r == '\n'
}

func isEnd(i int, runes []rune) bool {
	return i == len(runes)-1
}
