package service

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/skromesch/docgraph/internal/config"
)

// pagesService indexes n pages that all match "zebramarker".
func pagesService(t *testing.T, n int, opts ...func(*config.Config)) *Service {
	t.Helper()
	root := t.TempDir()
	for i := 1; i <= n; i++ {
		page := fmt.Sprintf("# Page %d\n\nzebramarker body%d.\n", i, i)
		if err := os.WriteFile(filepath.Join(root, fmt.Sprintf("P%d.md", i)), []byte(page), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dirService(t, root, opts...)
}

// Only the best hits come with their text; the rest is one line each.
func TestLowerHitsAreOneLineEach(t *testing.T) {
	out := pagesService(t, 5).Search("zebramarker", "keyword", 5, "")
	if n := strings.Count(out, "zebramarker body"); n != 3 {
		t.Errorf("%d hits with text, want 3:\n%s", n, out)
	}
	_, more, ok := strings.Cut(out, "More hits (read with read_document):\n")
	if !ok {
		t.Fatalf("no list of the other hits:\n%s", out)
	}
	lines := strings.Split(more, "\n")
	if len(lines) != 2 || !strings.HasPrefix(lines[0], "[4] P") || !strings.Contains(lines[0], ".md:1-3 | Page ") ||
		!strings.HasPrefix(lines[1], "[5] P") {
		t.Errorf("other hits: %q", lines)
	}
}

func TestAllHitsHaveTextWhenSkimmingOrTurnedOff(t *testing.T) {
	if out := pagesService(t, 5).Search("zebramarker", "keyword", 5, "none"); strings.Count(out, "zebramarker body") != 5 {
		t.Errorf("expand=none:\n%s", out)
	}
	off := func(c *config.Config) { c.Search.FullHits = 0 }
	if out := pagesService(t, 5, off).Search("zebramarker", "keyword", 5, ""); strings.Count(out, "zebramarker body") != 5 {
		t.Errorf("full_hits: 0:\n%s", out)
	}
}

// The sibling list names the sections next to the hit, not the file's first ones.
func TestOtherSectionsAreTheNearestOnes(t *testing.T) {
	var b strings.Builder
	b.WriteString("# Guide\n")
	for i := 1; i <= 12; i++ {
		word := "plain"
		if i == 9 {
			word = "zebramarker"
		}
		fmt.Fprintf(&b, "\n## Step%02d\n\n%s text.\n", i, word)
	}
	out := pageService(t, b.String()).Search("zebramarker", "keyword", 1, "")
	_, list, _ := strings.Cut(out, "(Other sections in this file: ")
	want := "Step07 (27-29); Step08 (31-33); Step10 (39-41); Step11 (43-45), +7 more)"
	if list != want {
		t.Errorf("got  %q\nwant %q", list, want)
	}
}
