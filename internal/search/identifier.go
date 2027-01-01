package search

import (
	"regexp"
	"strings"

	"github.com/skromesch/docgraph/internal/config"
)

// identifierRE finds what makes a word a name from code or configuration:
// an inner underscore, camelCase, two capitals in a row, letters mixed with
// digits, Header-Style hyphens, a --flag, a path, a dotted name or a::b.
var identifierRE = regexp.MustCompile(`[\p{L}\p{N}]_[\p{L}\p{N}]|\p{Ll}\p{Lu}|\p{Lu}{2}|\p{L}\p{N}|\p{N}\p{L}|\p{Lu}[\p{L}\p{N}]*-\p{Lu}|^--?\p{L}|/\p{L}|\p{L}\.\p{L}|::`)

// isIdentifierQuery reports whether the query is an identifier, alone or with
// one more word. In a longer query both retrievers have something to work with.
func isIdentifierQuery(query string) bool {
	words := strings.Fields(query)
	if len(words) == 0 || len(words) > 2 {
		return false
	}
	for _, w := range words {
		if identifierRE.MatchString(strings.Trim(w, "`'\"?!.,;:()")) {
			return true
		}
	}
	return false
}

// rrfWeights raises the keyword weight for an identifier query: the embedding of
// an identifier says little, while BM25 finds the exact word.
func rrfWeights(c config.RRF, query string) config.RRF {
	if isIdentifierQuery(query) {
		c.BM25Weight *= c.IdentifierBM25Weight
	}
	return c
}
