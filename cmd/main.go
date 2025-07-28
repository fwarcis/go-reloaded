package main

import (
	"fmt"
	"os"
)

func checkErr(err error) {
	if err != nil {
		panic(err.Error())
	}
}

// func checkFilePath(str string) {
// 	if
// }

func main() {
	inputPath := os.Args[1]
	outputPath := os.Args[2]

	inputInfo, err := os.Stat(inputPath)
	check(err)

	outputInfo, err := os.Stat(outputPath)
	check(err)

	if len(os.Args) != 3 {
		fmt.Println("Args must be input & output filepaths")
	}

	if !inputInfo.Mode().IsRegular() {
		fmt.Println("1st arg (input) must be a file")
	}

	if !outputInfo.Mode().IsRegular() {
		fmt.Println("2nd arg (output) must be a file")
	}

	file, openingErr := os.Open(inputPath)
	if openingErr != nil {
		panic("Error while opening file")
	}

	defer file.Close()

	buff := make([]byte, 1024)
	toRead, err := file.Read(buff)
	if err != nil {
		return
	}

	fmt.Print(string(buff[:toRead]))
}
