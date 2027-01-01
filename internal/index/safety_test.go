package index

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/skromesch/docgraph/internal/chunk"
	"github.com/skromesch/docgraph/internal/config"
)

func writeDoc(t *testing.T, root, rel, text string) {
	t.Helper()
	p := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestUnreadableDirectoryKeepsItsDocuments(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root reads everything")
	}
	root, db := t.TempDir(), newDB(t)
	writeDoc(t, root, "a.md", "# A\n\ntext\n")
	writeDoc(t, root, "locked/b.md", "# B\n\ntext\n")
	ix := New(db, config.Default(), nil, chunk.Heuristic)
	if _, err := ix.Index(root, nil, false); err != nil {
		t.Fatal(err)
	}
	locked := filepath.Join(root, "locked")
	os.Chmod(locked, 0)
	t.Cleanup(func() { os.Chmod(locked, 0o755) })
	s, err := ix.Index(root, nil, true)
	if err != nil {
		t.Fatal(err)
	}
	if s.Deleted != 0 || s.Failed != 1 || len(s.Errors) != 1 || count(t, db, "SELECT COUNT(*) FROM documents") != 2 {
		t.Errorf("%+v", s)
	}
	os.Chmod(locked, 0o755)
	os.Remove(filepath.Join(locked, "b.md")) // really gone: deleted
	if s, _ := ix.Index(root, nil, true); s.Deleted != 1 {
		t.Errorf("%+v", s)
	}
}

func TestMissingRootIsAnError(t *testing.T) {
	root, db := t.TempDir(), newDB(t)
	writeDoc(t, root, "a.md", "# A\n\ntext\n")
	ix := New(db, config.Default(), nil, chunk.Heuristic)
	ix.Index(root, nil, false)
	if _, err := ix.Index(filepath.Join(root, "typo"), nil, false); err == nil {
		t.Error("no error for a missing directory")
	}
	if n := count(t, db, "SELECT COUNT(*) FROM documents"); n != 1 {
		t.Errorf("%d documents left", n)
	}
}

func TestChunkSettingsChangeRechunksOnSync(t *testing.T) {
	root, db := copyDir(t, "../../testdata/fixtures/wiki"), newDB(t)
	cfg := config.Default()
	New(db, cfg, nil, chunk.Heuristic).Index(root, nil, false)
	cfg.Index.TargetTokens, cfg.Index.MaxTokens, cfg.Index.OverlapTokens = 30, 40, 5
	s, err := New(db, cfg, nil, chunk.Heuristic).Index(root, nil, true)
	if err != nil || s.Modified != s.Scanned || s.Scanned == 0 {
		t.Fatalf("%+v %v", s, err)
	}
	if s, _ := New(db, cfg, nil, chunk.Heuristic).Index(root, nil, true); s.Unchanged != s.Scanned {
		t.Errorf("second run: %+v", s)
	}
}

// An index written before the chunker was versioned has no record of its rules.
func TestIndexWithoutChunkerVersionIsRechunked(t *testing.T) {
	root, db := copyDir(t, "../../testdata/fixtures/wiki"), newDB(t)
	ix := New(db, config.Default(), nil, chunk.Heuristic)
	ix.Index(root, nil, false)
	if _, err := db.Conn.Exec("DELETE FROM metadata WHERE key = 'chunking'"); err != nil {
		t.Fatal(err)
	}
	if s, _ := ix.Index(root, nil, true); s.Modified != s.Scanned {
		t.Errorf("%+v", s)
	}
}
