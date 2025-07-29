package error_

import "fmt"

func Check(e error) {
	if e != nil {
		panic(e.Error())
	}
}

func Print(e error) {
	if e != nil {
		fmt.Println(e.Error())
	}
}
