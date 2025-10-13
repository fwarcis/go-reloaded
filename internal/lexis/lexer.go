package lexis

import (
	"fmt"

	"go-reloaded/pkg/errors"
)

type Lexer struct {
	Lexemes Lexemes
}

func (lxr *Lexer) Add(text string) {
	lexemes := separateByStopRune(text)

	assignModsWithoutNum(lexemes.Elements)
	lexemes.RemoveAll(Lexeme{})

	err := assignModsWithNum(lexemes.Elements)
	errors.PrintOnErr(err)

	lexemes.RemoveAll(Lexeme{})

	lxr.Lexemes.Append(lexemes.Elements...)
}

func (lxr *Lexer) Clear() {
	lxr.Lexemes = Lexemes{}
}

func assignModsWithoutNum(l []Lexeme) {
	for i := 0; len(l)-(i+_LEXEMES_FOR_MOD_WITHOUT_NUM) >= 0; {
		lexeme1 := &(l)[i]
		lexeme2 := &(l)[i+1]
		lexeme3 := &(l)[i+2]
		ThreeLexemesContent := lexeme1.Content + lexeme2.Content + lexeme3.Content

		if mod := modWithoutNum(ThreeLexemesContent); mod != nil {
			lexeme1.Content = ThreeLexemesContent
			lexeme1.Kind = MOD_L
			lexeme1.Modifier = *mod
			*lexeme2 = Lexeme{}
			*lexeme3 = Lexeme{}
			i += _LEXEMES_FOR_MOD_WITHOUT_NUM
		} else {
			i++
		}
	}
}

func assignModsWithNum(l []Lexeme) error {
	var mod *Modifier
	var err error

	for i := 0; len(l)-(i+_LEXEMES_FOR_MOD_WITH_NUM_PARTS) >= 0; {
		lexeme1 := &(l)[i]
		lexeme2 := &(l)[i+1]
		lexeme3 := &(l)[i+2]
		lexeme4 := &(l)[i+3]
		lexeme5 := &(l)[i+4]
		FiveLexemesContent := lexeme1.Content + lexeme2.Content +
			lexeme3.Content + lexeme4.Content + lexeme5.Content

		mod, err = modWithNum(FiveLexemesContent)
		if err != nil {
			fmt.Println(&err)
		}

		if mod != nil {
			lexeme1.Content = FiveLexemesContent
			lexeme1.Kind = MOD_L
			lexeme1.Modifier = *mod
			*lexeme2 = Lexeme{}
			*lexeme3 = Lexeme{}
			*lexeme4 = Lexeme{}
			*lexeme5 = Lexeme{}
			i += _LEXEMES_FOR_MOD_WITH_NUM_PARTS
		} else {
			i++
		}
	}

	return err
}
