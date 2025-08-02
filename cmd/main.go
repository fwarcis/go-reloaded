package main

import (
	"fmt"
	"os"

	"go-reloaded/cmd/lexis"
	"go-reloaded/pkg/error_"
	"go-reloaded/pkg/file"
)

func main() {
	inputPath := os.Args[1]
	outputPath := os.Args[2]

	_, inputErr := os.Stat(inputPath)
	error_.Print(inputErr)

	_, outputErr := os.Stat(outputPath)
	error_.Print(outputErr)

	if len(os.Args) != 3 {
		fmt.Println("Args must be input & output filepaths")
	}

	if inputErr != nil || outputErr != nil || len(os.Args) != 3 {
		os.Exit(1)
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
