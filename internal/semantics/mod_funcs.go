package semantics

import (
	"fmt"
	"strconv"
	"strings"

	"go-reloaded/internal/lexis"
)

type Modify = func(string) (string, error)

func choose(kind string) Modify {
	switch kind {
	case lexis.UP:
		return toUpper
	case lexis.LOW:
		return toLower
	case lexis.CAP:
		return capitilize
	case lexis.BIN:
		return dec(2)
	case lexis.HEX:
		return dec(16)
	}

	return nil
	// panic(fmt.Sprintf("Unknown kind %s", kind))
}

func toUpper(s string) (string, error) {
	return strings.ToUpper(s), nil
}

func toLower(s string) (string, error) {
	return strings.ToLower(s), nil
}

func capitilize(s string) (string, error) {
	if len(s) == 0 {
		return "", nil
	}

	runes := []rune(s)
	first := string(runes[0])
	return strings.ToUpper(first) + strings.ToLower(string(runes[1:])), nil
}

func dec(base int) Modify {
	return func(s string) (string, error) {
		decimal, err := strconv.ParseInt(s, base, 32)
		return fmt.Sprintf("%d", decimal), err
	}
}
