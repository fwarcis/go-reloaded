package main

import (
	"fmt"
	"os"

	"go-reloaded/internal/lexis"
	"go-reloaded/pkg/error_"
	"go-reloaded/pkg/file"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Args number must be 3")
		return
	}

	inputPath := os.Args[1]
	_, inputErr := os.Stat(inputPath)
	error_.Print(inputErr)

	outputPath := os.Args[2]
	_, outputErr := os.Stat(outputPath)
	error_.Print(outputErr)

	if inputErr != nil || outputErr != nil || len(os.Args) != 3 {
		return
	}

	input, e := os.Open(inputPath)
	error_.Check(e)

	reader := file.NewLineReader(input)
	lexer := lexis.Lexer{}

	for text := reader.Next(); text != ""; text = reader.Next() {
		lexer.Add(text)
	}

	for _, l := range lexer.Lexemes.Elements {
		fmt.Println(l)
		fmt.Println(l.Modifier)
	}
}
