package validation

import (
	"fmt"
	"os"
)

func IsOnlyTwoUserArgs() bool {
	if len(os.Args) != 3 {
		fmt.Println("Args must be input & output filepaths")
		return false
	}

	return true
}

func IsInputPath(file os.FileInfo) bool {
	if !file.Mode().IsRegular() {
		fmt.Println("1st arg (input) must be a filepath")
		return false
	}

	return true
}

func IsOutputPath(file os.FileInfo) bool {
	if !file.Mode().IsRegular() {
		fmt.Println("2nd arg (output) must be a filepath")
		return false
	}

	return true
}
