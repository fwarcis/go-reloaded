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
	_HEX = "hex"
	_BIN = "bin"
	_UP  = "up"
	_LOW = "low"
	_CAP = "cap"
)

var (
	_KINDS  = collections.NewCollection(_HEX, _BIN, _UP, _LOW, _CAP)
	_PUNCTS = collections.NewCollection(".", _COMMA, "!", "?", ":", ";")
)
