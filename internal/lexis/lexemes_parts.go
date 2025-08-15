package lexis

import "go-reloaded/pkg/collections"

const (
	_LPAREN = "("
	_RPAREN = ")"
	_COMMA  = ","
	_SPACE  = " "
)

const (
	_MOD   = "MOD"
	_DIGIT = "INT"
)

const (
	HEX = "hex"
	BIN = "bin"
	UP  = "up"
	LOW = "low"
	CAP = "cap"
)

var (
	_MODS   = collections.NewCollection(HEX, BIN, UP, LOW, CAP)
	_PUNCTS = collections.NewCollection(".", _COMMA, "!", "?", ":", ";")
)
