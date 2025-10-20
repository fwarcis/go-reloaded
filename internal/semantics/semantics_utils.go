package semantics

import "go-reloaded/internal/lexis"

func modifiable(kind string) bool {
	return kind == lexis.WORD_L || kind == lexis.CONJUCTION_L || kind == lexis.ARTICLE_L
}
