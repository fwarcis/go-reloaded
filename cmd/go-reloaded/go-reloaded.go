package main

import (
	"bufio"
	"fmt"
	"os"

	"go-reloaded/internal/lexis"
	"go-reloaded/internal/semantics"
	"go-reloaded/internal/syntax"
	"go-reloaded/pkg/errors"
)

func main() {
	neededArgsPassed := true
	if len(os.Args) != 3 {
		fmt.Println("usage: <input_filepath> <output_filepath>")
		neededArgsPassed = false
	}

	var input *os.File = nil
	var inputErr error = nil
	if len(os.Args) > 1 {
		input, inputErr = os.Open(os.Args[1])
	}
	errors.PrintOnErr(inputErr)
	defer input.Close()

	var output *os.File = nil
	var outputErr error = nil
	if len(os.Args) > 2 {
		output, outputErr = os.OpenFile(os.Args[2], os.O_WRONLY|os.O_TRUNC, os.ModeAppend)
	}
	errors.PrintOnErr(outputErr)
	defer output.Close()

	if inputErr != nil || outputErr != nil || !neededArgsPassed {
		return
	}

	scanner := bufio.NewScanner(input)
	lexer := lexis.Lexer{}
	for scanner.Scan() {
		if scanner.Text() == "" {
			_, err := output.WriteString("\n")
			errors.PrintOnErr(err)
			continue
		}

		lexer.Add(scanner.Text())
		semantics.Execute(&lexer.Lexemes)
		syntax.CorrectArticles(&lexer.Lexemes)
		handledText := syntax.ToText(lexer.Lexemes)

		lexer.Clear()

		_, err := output.WriteString(handledText + "\n")
		errors.PrintOnErr(err)
	}
}
