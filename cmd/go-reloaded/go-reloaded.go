package main

import (
	"fmt"
	"os"

	"go-reloaded/internal/lexis"
	"go-reloaded/internal/semantics"
	"go-reloaded/internal/syntax"
	"go-reloaded/pkg/errors"
	"go-reloaded/pkg/files"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Args number must be 3")
		return
	}

	inputPath := os.Args[1]
	_, inputErr := os.Stat(inputPath)
	errors.Print(inputErr)

	outputPath := os.Args[2]
	_, outputErr := os.Stat(outputPath)
	errors.Print(outputErr)

	if inputErr != nil || outputErr != nil || len(os.Args) != 3 {
		return
	}

	input, e := os.Open(inputPath)
	errors.Check(e)

	reader := files.NewLineReader(input)
	lexer := lexis.Lexer{}
	for text := reader.Next(); text != ""; text = reader.Next() {
		lexer.Add(text)
	}
	semantics.Execute(&lexer.Lexemes)
	text := syntax.ToText(lexer.Lexemes)

	// for _, l := range lexer.Lexemes.Elements {
	// 	fmt.Print(l.Content)
	// }
	fmt.Print(text)
}
