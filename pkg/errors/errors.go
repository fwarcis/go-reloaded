package errors

import "fmt"

func PanicOnErr(e error) {
	if e != nil {
		panic(e.Error())
	}
}

func PrintOnErr(e error) {
	if e != nil {
		fmt.Println(e.Error())
	}
}
