package lexis

type Lexeme struct {
	Position int
	Content  string
	Modifier *Modifier
}
