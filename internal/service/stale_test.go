package service

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func pageService(t *testing.T, text string) *Service {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "page.md"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return dirService(t, root)
}

const staleNote = "file changed since indexing"

func TestTocMarkerIsNotAChange(t *testing.T) {
	out := pageService(t, "# Page\n\n[[_TOC_]]\n\nzebramarker text.\n").Search("zebramarker", "keyword", 3, "")
	if strings.Contains(out, staleNote) || !strings.Contains(out, "zebramarker text.") {
		t.Error(out)
	}
}

func TestUnicodeLineSeparatorKeepsLineNumbers(t *testing.T) {
	svc := pageService(t, "# Page\n\none\u2028two\n\n## Next\n\nzebramarker here.\n")
	out := svc.Search("zebramarker", "keyword", 3, "")
	if strings.Contains(out, staleNote) || !strings.Contains(out, "page.md:5-7") {
		t.Error(out)
	}
	if got := svc.Grep("zebramarker", false, "", true, 10, false); !strings.Contains(got, "  7: zebramarker") {
		t.Error(got)
	}
	if got := svc.ReadDocument("page.md", 7, 7); !strings.Contains(got, "zebramarker here.") {
		t.Error(got)
	}
}

func longLine(words int) string {
	var b strings.Builder
	for i := 0; i < words; i++ {
		fmt.Fprintf(&b, "word%04d ", i)
	}
	return strings.TrimSpace(b.String())
}

// A line over max_tokens is split into word runs: each part is only a piece of the line.
func TestPartOfLongLineExpandsToSection(t *testing.T) {
	out := pageService(t, "# Page\n\n"+longLine(400)+"\n").Search("word0300", "keyword", 1, "")
	if strings.Contains(out, staleNote) || !strings.Contains(out, "word0000") || !strings.Contains(out, "word0399") {
		t.Error(out)
	}
}

func TestPartOfHugeLineReturnsOnlyThePart(t *testing.T) {
	svc := pageService(t, "# Page\n\n"+longLine(5000)+"\n")
	out := svc.Search("word3000", "keyword", 1, "")
	if strings.Contains(out, staleNote) || !strings.Contains(out, "word3000") || !strings.Contains(out, "(truncated: read lines 1-3") {
		t.Error(out)
	}
	if n := svc.counter(out); n > MaxExpandTokens {
		t.Errorf("response has %d tokens", n)
	}
}

func TestEditedFileIsStillReportedAsChanged(t *testing.T) {
	svc := pageService(t, "# Page\n\nzebramarker text.\n")
	os.WriteFile(filepath.Join(svc.SourceRoot, "page.md"), []byte("# Page\n\nsomething else.\n"), 0o644)
	if out := svc.Search("zebramarker", "keyword", 1, ""); !strings.Contains(out, staleNote) {
		t.Error(out)
	}
}
