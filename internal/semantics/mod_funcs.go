package semantics

import (
	"fmt"
	"strconv"
	"strings"

	"go-reloaded/internal/lexis"
	"go-reloaded/pkg/errors"
)

type Modify = func(string) string

func choose(kind string) Modify {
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
	if len(s) == 0 {
		return ""
	}

	runes := []rune(s)
	first := string(runes[0])
	return strings.ToUpper(first) + string(runes[1:])
}

func dec(base int) Modify {
	return func(s string) string {
		decimal, err := strconv.ParseInt(s, base, 64)
		errors.PanicOnErr(err)
		return fmt.Sprintf("%d", decimal)
	}
}
