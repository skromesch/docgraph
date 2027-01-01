package search

import (
	"testing"

	"golang.org/x/text/unicode/norm"
)

func TestMatchQueryComposesDecomposedInput(t *testing.T) {
	if got, want := BuildMatchQuery(norm.NFD.String("kézikönyv"), 0, 1), `"kézikönyv"`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
