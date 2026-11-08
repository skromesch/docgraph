package eval_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/skromesch/docgraph/internal/chunk"
	"github.com/skromesch/docgraph/internal/config"
	"github.com/skromesch/docgraph/internal/eval"
	"github.com/skromesch/docgraph/internal/index"
	"github.com/skromesch/docgraph/internal/model"
	"github.com/skromesch/docgraph/internal/search"
	"github.com/skromesch/docgraph/internal/service"
	"github.com/skromesch/docgraph/internal/store"
)

func TestEvaluateExpandCoverage(t *testing.T) {
	root := t.TempDir()
	var b strings.Builder
	b.WriteString("# Guide\n\n## Install\n\n")
	for i := 1; i <= 60; i++ {
		fmt.Fprintf(&b, "Install line %03d keeps the filler text long enough for one line.\n", i)
	}
	b.WriteString("zebramarker\n")
	os.WriteFile(filepath.Join(root, "guide.md"), []byte(b.String()), 0o644)
	db, err := store.Open(filepath.Join(t.TempDir(), "docgraph.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	cfg := config.Default()
	cfg.Embedding.Model = "heuristic"
	if _, err := index.New(db, cfg, nil, chunk.Heuristic).Index(root, nil, false); err != nil {
		t.Fatal(err)
	}
	svc := service.New(db, cfg, root)
	expand := func(rs []model.SearchResult, m string) []eval.Span {
		var out []eval.Span
		for _, b := range svc.Expand(rs, m) {
			out = append(out, eval.Span{Path: b.Path, Start: b.Start, End: b.End, Tokens: b.Tokens})
		}
		return out
	}
	cases := []eval.Case{{ID: "q1", Query: "zebramarker", ExpectedDocuments: []string{"guide.md"},
		ExpectedSections: []string{"Guide > Install"}}}
	bm25 := &search.BM25{DB: db, Cfg: cfg.Search.BM25}
	rows, err := eval.EvaluateExpand(db, "keyword", bm25.Search, 8, []string{"none", "section"}, expand, cases)
	if err != nil {
		t.Fatal(err)
	}
	if rows[0].Covered != 0 || rows[1].Covered != 1 || rows[1].Sectioned != 1 {
		t.Fatalf("coverage none=%d section=%d", rows[0].Covered, rows[1].Covered)
	}
	if rows[1].Tokens[0] <= rows[0].Tokens[0] {
		t.Errorf("section response (%d tokens) should be larger than none (%d)", rows[1].Tokens[0], rows[0].Tokens[0])
	}
	if out := eval.FormatExpandTable(rows, 8); !strings.Contains(out, "keyword / section") {
		t.Errorf("table:\n%s", out)
	}
}
