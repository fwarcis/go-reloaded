package lexis

import (
	"go-reloaded/pkg/collections"
)

const (
	HEX = "hex"
	BIN = "bin"
	UP  = "up"
	LOW = "low"
	CAP = "cap"
)

var (
	_MODS          = collections.NewCollection(HEX, BIN, UP, LOW, CAP)
	_PWORD_PUNCTS  = collections.NewCollection(".", ",", "!", "?", ":", ";", ")", "'", "\"")
	_NWORD_PUNCTS  = collections.NewCollection("(", "'", "\"")
	_QUOTE_PUNCTS  = collections.NewCollection("'", "\"")
	_BETWEEN_WORDS = collections.NewCollection("")
	_PUNCTS        = _PWORD_PUNCTS.Concat(_NWORD_PUNCTS, _NWORD_PUNCTS, _QUOTE_PUNCTS)
	_ARTICLES      = collections.NewCollection("a", "an", "the")
	_CONJUCTIONS   = collections.NewCollection("or", "and")
)
