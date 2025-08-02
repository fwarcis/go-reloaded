package lexis

import "go-reloaded/pkg/strings_"

const (
	LPAREN = "("
	RPAREN = ")"
	COMMA  = ","
	SPACE  = " "
)

const (
	MOD   = "MOD"
	DIGIT = "INT"
)

const (
	HEX = "hex"
	BIN = "bin"
	UP  = "up"
	LOW = "low"
	CAP = "cap"
)

var KINDS = strings_.NewStrings(HEX, BIN, UP, LOW, CAP)
