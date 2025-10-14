package lexis

import (
	"go-reloaded/pkg/collections"
)

type Lexemes = collections.Collection[Lexeme]

const (
	WORD_L        = "word"
	ARTICLE_L     = "article"
	CONJUCTION_L  = "conjunction"
	PWORD_PUNCT_L = "punctuation close to previous word"
	NWORD_PUNCT_L = "punctuation close to next word"
	MOD_L         = "mod"
)

func separateByStopRune(text string) Lexemes {
	runes := []rune(text)
	lexeme := Lexeme{}
	lexemes := Lexemes{}
	single_quote_puncts := 0
	double_quote_puncts := 0

	for i, r := range runes {
		if !isStopRune(r) {
			lexeme.Content += string(r)
		} else if isStopRune(r) && lexeme.Content != "" {
			setKind(&lexeme)
			lexemes.Append(lexeme)
			lexeme = Lexeme{}
		}

		if isStopRune(r) && r != ' ' {
			if isNextWordPunctNotQuotation(r) ||
				r == '\'' && isOpeningQuotationMark(r, single_quote_puncts) ||
				r == '"' && isOpeningQuotationMark(r, double_quote_puncts) {
				lexemes.Append(Lexeme{Content: string(r), Kind: NWORD_PUNCT_L})
			} else if isPrevWordPunctNotQuotation(r) ||
				r == '\'' && isClosingQuotationMark(r, single_quote_puncts) ||
				r == '"' && isClosingQuotationMark(r, double_quote_puncts) {
				lexemes.Append(Lexeme{Content: string(r), Kind: PWORD_PUNCT_L})
			}

			switch r {
			case '\'':
				single_quote_puncts++
			case '"':
				double_quote_puncts++
			}
		}

		if i+1 == len(runes) && lexeme.Content != "" {
			setKind(&lexeme)
			lexemes.Append(lexeme)
			lexeme = Lexeme{}

		}
	}

	return lexemes
}

type Lexeme struct {
	Content  string
	Kind     string
	Modifier Modifier
}

func setKind(lexeme *Lexeme) {
	if ContainsInAnyForm(_ARTICLES, lexeme.Content) {
		lexeme.Kind = ARTICLE_L
	} else if ContainsInAnyForm(_CONJUCTIONS, lexeme.Content) {
		lexeme.Kind = CONJUCTION_L
	} else {
		lexeme.Kind = WORD_L
	}
}

func isOpeningQuotationMark(r rune, counter int) bool {
	return _QUOTE_PUNCTS.Contains(string(r)) && counter%2 == 0
}

func isClosingQuotationMark(r rune, counter int) bool {
	return _QUOTE_PUNCTS.Contains(string(r)) && counter%2 == 1
}

func isPrevWordPunctNotQuotation(r rune) bool {
	return _PWORD_PUNCTS.Contains(string(r)) && !_QUOTE_PUNCTS.Contains(string(r))
}

func isNextWordPunctNotQuotation(r rune) bool {
	return _NWORD_PUNCTS.Contains(string(r)) && !_QUOTE_PUNCTS.Contains(string(r))
}
