package search

import (
	"testing"

	"github.com/skromesch/docgraph/internal/config"
)

func TestIsIdentifierQuery(t *testing.T) {
	for q, want := range map[string]bool{
		"X-Company-Id":              true,
		"user_account_id":           true,
		"maxUploadSize":             true,
		"realm_access.roles":        true,
		"--keyword-only":            true,
		"/api/v1/items":             true,
		"ERR42":                     true,
		"AssetService osztály":      true, // an identifier and one more word
		"`path_weights`?":           true,
		"leltár":                    false,
		"leltár lezárása":           false,
		"Leltár 2024":               false, // a bare number names nothing
		"Claude-dal":                false,
		"read-only":                 false,
		"what does X-Company-Id do": false, // a question: both retrievers count
		"":                          false,
	} {
		if got := isIdentifierQuery(q); got != want {
			t.Errorf("isIdentifierQuery(%q) = %v, want %v", q, got, want)
		}
	}
}

func TestIdentifierQueryRaisesKeywordWeight(t *testing.T) {
	c := config.Default().Search.RRF
	if got := rrfWeights(c, "path_weights"); got.BM25Weight != 5 || got.VectorWeight != 1 {
		t.Errorf("identifier: %+v", got)
	}
	if got := rrfWeights(c, "how are results ranked"); got != c {
		t.Errorf("question: %+v", got)
	}
	c.IdentifierBM25Weight = 1 // off
	if got := rrfWeights(c, "path_weights"); got.BM25Weight != 1 {
		t.Errorf("off: %+v", got)
	}
}
