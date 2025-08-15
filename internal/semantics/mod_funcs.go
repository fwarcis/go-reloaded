package semantics

import (
	"fmt"
	"strconv"
	"strings"

	"go-reloaded/internal/lexis"
	"go-reloaded/pkg/errors"
)

type ModFunc = func(string) string

func choose(kind string) ModFunc {
	switch kind {
	case lexis.UP:
		return strings.ToUpper
	case lexis.LOW:
		return strings.ToLower
	case lexis.CAP:
		return capitilize
	case lexis.BIN:
		return dec(2)
	case lexis.HEX:
		return dec(16)
	}

	panic(fmt.Sprintf("Unknown kind %s", kind))
}

func capitilize(s string) string {
	runes := []rune(s)
	first := string(runes[0])
	return strings.ToUpper(first) + string(runes[1:])
}

func dec(base int) ModFunc {
	return func(s string) string {
		decimal, e := strconv.ParseInt(s, base, 64)
		errors.Check(e)
		return fmt.Sprintf("%d", decimal)
	}
}
