package eval

import (
	"fmt"
	"slices"
	"strings"

	"github.com/skromesch/docgraph/internal/model"
	"github.com/skromesch/docgraph/internal/store"
)

// Span is one block of an expanded search response.
type Span struct {
	Path       string
	Start, End int
	Tokens     int
	Truncated  bool
}

// ExpandFunc expands ranked results in one expand mode.
type ExpandFunc func(results []model.SearchResult, mode string) []Span

// ExpandResult measures what the agent receives for one search mode and one
// expand mode: response size, whether an expected section arrives whole, and
// how often the size limit cut a block. Ranking is not affected by expand.
type ExpandResult struct {
	Label     string
	Tokens    []int // per query: all blocks
	Covered   int   // queries whose response holds a whole expected section
	Sectioned int   // queries with expected_sections
	Blocks    int
	Truncated int
}

// sectionRange is the line range of a section's own text (its chunks with
// exactly that heading path), or of the section with its subsections when it
// has no text of its own.
func sectionRange(db *store.DB, doc, section string) (int, int, bool) {
	q := "SELECT MIN(c.start_line), MAX(c.end_line) FROM chunks c JOIN documents d ON d.id = c.document_id " +
		"WHERE d.path = ? AND "
	for _, cond := range []string{"c.heading_path = ?", "(c.heading_path = ? OR substr(c.heading_path, 1, length(?) + 3) = ? || ' > ')"} {
		args := []any{doc, section}
		if strings.Contains(cond, "substr") {
			args = append(args, section, section)
		}
		var a, b *int
		if db.Conn.QueryRow(q+cond, args...).Scan(&a, &b) == nil && a != nil {
			return *a, *b, true
		}
	}
	return 0, 0, false
}

func covers(spans []Span, doc string, a, b int) bool {
	return slices.ContainsFunc(spans, func(s Span) bool { return s.Path == doc && s.Start <= a && b <= s.End })
}

// EvaluateExpand runs each query once at depth k and expands the results in
// every mode.
func EvaluateExpand(db *store.DB, label string, search SearchFunc, k int, modes []string, expand ExpandFunc, cases []Case) ([]ExpandResult, error) {
	out := make([]ExpandResult, len(modes))
	for i, m := range modes {
		out[i].Label = label + " / " + m
	}
	for _, c := range cases {
		hits, err := search(c.Query, k)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", c.ID, err)
		}
		hits = hits[:min(k, len(hits))]
		for i, m := range modes {
			spans := expand(hits, m)
			total := 0
			for _, s := range spans {
				total += s.Tokens
				if s.Truncated {
					out[i].Truncated++
				}
			}
			out[i].Tokens = append(out[i].Tokens, total)
			out[i].Blocks += len(spans)
			if len(c.ExpectedSections) == 0 {
				continue
			}
			out[i].Sectioned++
			hit := false
			for _, d := range c.ExpectedDocuments {
				for _, sec := range c.ExpectedSections {
					if a, b, ok := sectionRange(db, d, sec); ok && covers(spans, d, a, b) {
						hit = true
					}
				}
			}
			if hit {
				out[i].Covered++
			}
		}
	}
	return out, nil
}

func FormatExpandTable(rows []ExpandResult, k int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%-34s%8s%8s%8s%10s%11s", fmt.Sprintf("top %d", k), "tok avg", "median", "max", "coverage", "truncated")
	for _, r := range rows {
		ts := slices.Clone(r.Tokens)
		slices.Sort(ts)
		avg, med, mx := 0.0, 0, 0
		if len(ts) > 0 {
			sum := 0
			for _, t := range ts {
				sum += t
			}
			avg, med, mx = float64(sum)/float64(len(ts)), ts[len(ts)/2], ts[len(ts)-1]
		}
		trunc := 0.0
		cov := fmt.Sprintf("%10s", "-") // no expected_sections in the dataset
		if r.Sectioned > 0 {
			cov = fmt.Sprintf("%10.3f", float64(r.Covered)/float64(r.Sectioned))
		}
		if r.Blocks > 0 {
			trunc = float64(r.Truncated) / float64(r.Blocks)
		}
		fmt.Fprintf(&b, "\n%-34s%8.0f%8d%8d%s%11.3f", r.Label, avg, med, mx, cov, trunc)
	}
	return b.String()
}
