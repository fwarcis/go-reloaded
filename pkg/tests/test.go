package tests

import (
	"fmt"
	"testing"
)

type Test[T any] struct {
	T        *testing.T
	Expected []T
	Got      []T
}

func (test *Test[T]) Check(success bool) {
	if !success {
		test.T.Fail()

		fmt.Println("Expected:")
		for _, e := range test.Expected {
			fmt.Printf("%v\n", e)
		}

		fmt.Println("\nGot:")
		for _, g := range test.Got {
			fmt.Printf("%v\n", g)
		}
		fmt.Println()
	}
}
