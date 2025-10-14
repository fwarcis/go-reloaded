package tests

import (
	"bufio"
	"os"
	"testing"

	"go-reloaded/internal/lexis"
	"go-reloaded/internal/semantics"
	"go-reloaded/internal/syntax"
	"go-reloaded/pkg/errors"
)

const (
	INPUT_ASSETS_DIR  = "../../assets/inputs/"
	OUTPUT_ASSETS_DIR = "../../assets/outputs/"
)

func TestPunctuationsAsset(t *testing.T) {
	inputText := handleInputFromAssets(INPUT_ASSETS_DIR + "punctuations.txt")
	if inputText != textFromOutputAssets(OUTPUT_ASSETS_DIR+"punctuations.txt") {
		t.FailNow()
	}
}

func TestArticlesAsset(t *testing.T) {
	inputText := handleInputFromAssets(INPUT_ASSETS_DIR + "articles.txt")
	if inputText != textFromOutputAssets(OUTPUT_ASSETS_DIR+"articles.txt") {
		t.FailNow()
	}
}

func TestModifiersAsset(t *testing.T) {
	inputText := handleInputFromAssets(INPUT_ASSETS_DIR + "modifiers.txt")
	if inputText != textFromOutputAssets(OUTPUT_ASSETS_DIR+"modifiers.txt") {
		t.FailNow()
	}
}

func handleInputFromAssets(path string) string {
	file, err := os.Open(path)
	errors.PanicOnErr(err)
	scanner := bufio.NewScanner(file)

	handledText := ""
	lexer := lexis.Lexer{}
	for scanner.Scan() {
		textToHandle := scanner.Text()

		lexer.Add(textToHandle)
		semantics.Execute(&lexer.Lexemes)
		syntax.CorrectArticles(&lexer.Lexemes)
		handledText += syntax.ToText(lexer.Lexemes) + "\n"
		lexer.Clear()
	}

	return handledText
}

func textFromOutputAssets(path string) string {
	file, err := os.Open(path)
	errors.PanicOnErr(err)
	scanner := bufio.NewScanner(file)

	text := ""
	for scanner.Scan() {
		text += scanner.Text() + "\n"
	}

	return text
}
