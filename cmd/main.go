package main

import (
	"os"

	"go-reloaded/cmd/validation"
	"go-reloaded/pkg/error_"
	"go-reloaded/pkg/file"
)

func main() {
	isOnlyTwoUserArgs := validation.IsOnlyTwoUserArgs()

	inputPath := os.Args[1]
	outputPath := os.Args[2]

	inputInfo, e := os.Stat(inputPath)
	error_.Check(e)
	isInputPath := validation.IsInputPath(inputInfo)

	outputInfo, e := os.Stat(outputPath)
	error_.Check(e)
	isOutputPath := validation.IsOutputPath(outputInfo)

	if !isOnlyTwoUserArgs || !isInputPath || !isOutputPath {
		os.Exit(1)
		return
	}

	reader := file.CreateReader(inputPath)

	for text := reader.Next(); text != ""; text = reader.Next() {
	}

	reader.File.Close()
}
