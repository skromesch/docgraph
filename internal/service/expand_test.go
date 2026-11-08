package service

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/skromesch/docgraph/internal/chunk"
	"github.com/skromesch/docgraph/internal/config"
	"github.com/skromesch/docgraph/internal/index"
	"github.com/skromesch/docgraph/internal/store"
	"github.com/skromesch/docgraph/internal/testutil"
	"github.com/skromesch/docgraph/internal/textutil"
)

func dirService(t *testing.T, root string, opts ...func(*config.Config)) *Service {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), ".docgraph", "docgraph.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	cfg := config.Default()
	cfg.Embedding.Model = "heuristic"
	for _, o := range opts {
		o(&cfg)
	}
	if _, err := index.New(db, cfg, nil, chunk.Heuristic).Index(root, nil, false); err != nil {
		t.Fatal(err)
	}
	svc := New(db, cfg, root)
	svc.SetEmbedder(nil)
	return svc
}

// guide writes a page whose Install section (n filler lines, ~20 tokens each)
// is split into parts; marks maps a filler line number to an extra word.
func guide(t *testing.T, n int, marks map[int]string, opts ...func(*config.Config)) (*Service, string) {
	t.Helper()
	root := t.TempDir()
	var b strings.Builder
	b.WriteString("# Guide\n\nIntro text alphamarker.\n\n## Install\n\n")
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&b, "Install line %03d keeps the filler text long enough for one line. %s\n", i, marks[i])
	}
	b.WriteString("\n## Other\n\nShort sibling betamarker.\n")
	os.WriteFile(filepath.Join(root, "guide.md"), []byte(b.String()), 0o644)
	return dirService(t, root, opts...), root
}

func noDedup(c *config.Config) { c.Search.DedupSections = false }

var header = regexp.MustCompile(`(?m)^\[([\d, ]+)\] (\S+):(\d+)-(\d+)$`)

type block struct {
	ranks      string
	start, end int
	text       string
}

func blocksOf(t *testing.T, out string) []block {
	t.Helper()
	var bs []block
	for _, part := range strings.Split(out, "\n\n---\n\n") {
		m := header.FindStringSubmatch(part)
		if m == nil {
			continue
		}
		a, _ := strconv.Atoi(m[3])
		b, _ := strconv.Atoi(m[4])
		bs = append(bs, block{m[1], a, b, part})
	}
	if len(bs) == 0 {
		t.Fatalf("no blocks in:\n%s", out)
	}
	return bs
}

func lineOf(t *testing.T, root, needle string) int {
	t.Helper()
	raw, _ := os.ReadFile(filepath.Join(root, "guide.md"))
	for i, l := range strings.Split(string(raw), "\n") {
		if strings.Contains(l, needle) {
			return i + 1
		}
	}
	t.Fatalf("%q not found", needle)
	return 0
}

func TestExpandModes(t *testing.T) {
	svc, root := guide(t, 60, map[int]string{30: "zebramarker"})
	install, other := lineOf(t, root, "## Install"), lineOf(t, root, "## Other")
	hit := lineOf(t, root, "zebramarker")

	none := blocksOf(t, svc.Search("zebramarker", "keyword", 1, "none"))[0]
	if none.start <= install || none.end >= other-1 || hit < none.start || hit > none.end {
		t.Errorf("none should be one part around line %d: %d-%d", hit, none.start, none.end)
	}

	sec := blocksOf(t, svc.Search("zebramarker", "keyword", 1, ""))[0]
	if sec.start != install || sec.end != other-2 {
		t.Errorf("section: got %d-%d, want %d-%d", sec.start, sec.end, install, other-2)
	}
	for i := 1; i <= 60; i++ {
		if n := strings.Count(sec.text, fmt.Sprintf("Install line %03d ", i)); n != 1 {
			t.Fatalf("line %03d appears %d times in the section block", i, n)
		}
	}
	if strings.Contains(sec.text, "truncated") || strings.Contains(sec.text, "alphamarker") {
		t.Errorf("section block:\n%s", sec.text)
	}

	par := blocksOf(t, svc.Search("zebramarker", "keyword", 1, "parent"))[0]
	if par.start != 1 || !strings.Contains(par.text, "alphamarker") || strings.Contains(par.text, "betamarker") {
		t.Errorf("parent: %d-%d\n%s", par.start, par.end, par.text)
	}

	nb := blocksOf(t, svc.Search("zebramarker", "keyword", 1, "neighbors"))[0]
	if nb.start >= none.start || nb.end <= none.end {
		t.Errorf("neighbors %d-%d should wrap none %d-%d", nb.start, nb.end, none.start, none.end)
	}

	if out := svc.Search("zebramarker", "keyword", 1, "whole"); !strings.HasPrefix(out, "Unknown expand 'whole'") {
		t.Errorf("got %q", out)
	}
}

func TestExpandMergesHitsOfOneSection(t *testing.T) {
	svc, _ := guide(t, 60, map[int]string{3: "kiwimarker", 57: "kiwimarker"}, noDedup)
	bs := blocksOf(t, svc.Search("kiwimarker", "keyword", 5, ""))
	if len(bs) != 1 || bs[0].ranks != "1, 2" {
		t.Fatalf("want one block for ranks 1, 2:\n%v", bs)
	}
	if strings.Contains(bs[0].text, "Other sections in this file: Install") {
		t.Errorf("the shown section is listed as other:\n%s", bs[0].text)
	}
	if none := blocksOf(t, svc.Search("kiwimarker", "keyword", 5, "none")); len(none) != 2 {
		t.Errorf("none should keep two blocks, got %d", len(none))
	}
}

func TestExpandTruncatesAroundHit(t *testing.T) {
	svc, root := guide(t, 200, map[int]string{150: "zebramarker"})
	hit := lineOf(t, root, "zebramarker")
	b := blocksOf(t, svc.Search("zebramarker", "keyword", 1, ""))[0]
	if hit < b.start || hit > b.end || !strings.Contains(b.text, "zebramarker") {
		t.Fatalf("hit line %d outside %d-%d", hit, b.start, b.end)
	}
	m := regexp.MustCompile(`\(truncated: read lines (\d+)-(\d+) with read_document\)`).FindStringSubmatch(b.text)
	if m == nil || m[1] != strconv.Itoa(lineOf(t, root, "## Install")) {
		t.Fatalf("truncation note: %v\n%s", m, b.text)
	}
	if n := chunk.Heuristic(b.text); n > MaxExpandTokens+100 {
		t.Errorf("block has %d tokens", n)
	}
}

func TestExpandStaleFileFallsBack(t *testing.T) {
	svc, root := guide(t, 60, map[int]string{30: "zebramarker"})
	p := filepath.Join(root, "guide.md")
	raw, _ := os.ReadFile(p)
	os.WriteFile(p, append([]byte("# New first line\n\n"), raw...), 0o644)
	b := blocksOf(t, svc.Search("zebramarker", "keyword", 1, ""))[0]
	if !strings.Contains(b.text, "the file changed since indexing") || !strings.Contains(b.text, "zebramarker") {
		t.Errorf("want the indexed text with a note:\n%s", b.text)
	}
}

// Expansion relies on every chunk's content being its lines of the file
// (blank-line runs aside).
func TestChunkContentMatchesFileLines(t *testing.T) {
	svc := dirService(t, testutil.Fixtures())
	rows, err := svc.DB.Conn.Query("SELECT d.path, c.content, c.start_line, c.end_line FROM chunks c JOIN documents d ON d.id = c.document_id")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		var p, content string
		var a, b int
		rows.Scan(&p, &content, &a, &b)
		raw, err := svc.contentFor(p)
		if err != nil {
			t.Fatal(err)
		}
		ls := textutil.SplitLines(textutil.DecodeFile(raw))
		if !sameText(ls[a-1:b], content) {
			t.Errorf("%s:%d-%d: content differs from the file lines", p, a, b)
		}
		n++
	}
	if n == 0 {
		t.Fatal("no chunks")
	}
}

func TestExpandMergedBlockKeepsEveryHit(t *testing.T) {
	svc, root := guide(t, 200, map[int]string{3: "kiwimarker", 150: "kiwimarker"}, noDedup)
	bs := blocksOf(t, svc.Search("kiwimarker", "keyword", 5, ""))
	for _, needle := range []string{"line 003 ", "line 150 "} {
		ln := lineOf(t, root, "Install "+needle)
		if !slices.ContainsFunc(bs, func(b block) bool { return b.start <= ln && ln <= b.end }) {
			t.Errorf("hit at line %d is in no block: %v", ln, bs)
		}
	}
	if !strings.Contains(bs[0].text, "(truncated: read lines "+strconv.Itoa(lineOf(t, root, "## Install"))+"-") {
		t.Errorf("want a note with the whole section range:\n%s", bs[0].text)
	}
}

func TestExpandParentJoinsAcrossBlankLines(t *testing.T) {
	svc := dirService(t, testutil.Fixtures())
	bs := blocksOf(t, svc.Search("permissions", "keyword", 1, "parent"))
	if len(bs) != 1 || bs[0].start != 5 || bs[0].end != 11 {
		t.Fatalf("want one Inventory.md:5-11 block, got %v", bs)
	}
}

func TestExpandIgnoresBlankLineRuns(t *testing.T) {
	root := t.TempDir()
	var b strings.Builder
	b.WriteString("# Guide\n\n## Install\n\n")
	for i := 1; i <= 60; i++ {
		fmt.Fprintf(&b, "Install line %03d keeps the filler text long enough for one line.\n\n\n", i)
	}
	b.WriteString("zebramarker\n")
	os.WriteFile(filepath.Join(root, "guide.md"), []byte(b.String()), 0o644)
	svc := dirService(t, root)
	out := svc.Search("zebramarker", "keyword", 1, "none")
	if strings.Contains(out, "changed since indexing") {
		t.Fatalf("a split part with blank-line runs is reported as stale:\n%s", out)
	}
}

func TestDedupSectionsFillsTopK(t *testing.T) {
	svc, _ := guide(t, 60, map[int]string{3: "kiwimarker", 57: "kiwimarker"})
	bs := blocksOf(t, svc.Search("kiwimarker sibling", "keyword", 2, "none"))
	if len(bs) != 2 || strings.Count(bs[0].text+bs[1].text, "Section: Guide > Install") != 1 ||
		!strings.Contains(bs[0].text+bs[1].text, "betamarker") {
		t.Fatalf("want the Install section once and the Other section:\n%v", bs)
	}
	if strings.Contains(svc.Search("kiwimarker", "keyword", 1, ""), "Other sections in this file: Guide (1-3); Install") {
		t.Error("the shown section is listed as other")
	}
}

func TestPathWeightsDemoteArchive(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "Archive"), 0o755)
	os.WriteFile(filepath.Join(root, "Archive", "old.md"), []byte("# Old\n\nquokka quokka quokka\n"), 0o644)
	os.WriteFile(filepath.Join(root, "new.md"), []byte("# New\n\nThe quokka page, with more words around the quokka.\n"), 0o644)
	top := func(svc *Service) string {
		return blocksOf(t, svc.Search("quokka", "keyword", 2, "none"))[0].text
	}
	if !strings.Contains(top(dirService(t, root)), "Archive/old.md") {
		t.Fatal("setup: without weights the archive page should rank first")
	}
	weighted := dirService(t, root, func(c *config.Config) { c.Search.PathWeights = map[string]float64{"Archive/": 0.5} })
	if !strings.Contains(top(weighted), "new.md") {
		t.Fatalf("with Archive/ weighted 0.5 the new page should rank first:\n%s", top(weighted))
	}
}
