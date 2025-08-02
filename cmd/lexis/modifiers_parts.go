package lexis

import "go-reloaded/pkg/strings_"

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

var _KINDS = strings_.NewStrings(_HEX, _BIN, _UP, _LOW, _CAP)
