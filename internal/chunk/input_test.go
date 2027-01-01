package chunk

import (
	"strings"
	"testing"

	"github.com/skromesch/docgraph/internal/parse"
)

// The whole embedded text (prefix, header, content) has to fit the model input,
// otherwise the model silently drops the end of the chunk.
func TestEmbeddingTextFitsModelInput(t *testing.T) {
	count := hfCounter(t)
	p := "Folyamatok/Készletkezelés/Leltározási-folyamatok/Leltár-lezárása-és-jóváhagyása.md"
	sentence := "A leltár lezárása után a készlet módosul. "
	body := ""
	for count(body+sentence) <= 470 {
		body += sentence
	}
	for name, text := range map[string]string{
		"unsplit": "# Leltár lezárása\n\n" + body,
		"split":   "# Leltár lezárása\n\n" + strings.Repeat(body+"\n\n", 3),
	} {
		for _, c := range Document(p, parse.For(p).Parse(p, text), DefaultOptions(), count) {
			if n := count("passage: "+c.EmbeddingText) + 2; n > 512 { // + <s>, </s>
				t.Errorf("%s part %d: %d tokens", name, c.Part, n)
			}
		}
	}
}
