package lexis

type Lexemes struct {
	Elements []Lexeme
}

func (lxs *Lexemes) Append(l ...Lexeme) {
	lxs.Elements = append(lxs.Elements, l...)
}
