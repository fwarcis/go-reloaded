package lexis

type Lexeme struct {
	Content  string
	Modifier *Modifier
}

type Modifier struct {
	Kind   string
	ToTurn int
}
