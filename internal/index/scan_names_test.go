package index

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"

	"github.com/skromesch/docgraph/internal/config"
)

func TestScanPlainTextNames(t *testing.T) {
	root := t.TempDir()
	for _, f := range []string{"README", "sub/Changelog", "notes.text", "Makefile", "LICENSE.md"} {
		os.MkdirAll(filepath.Dir(filepath.Join(root, f)), 0o755)
		os.WriteFile(filepath.Join(root, f), []byte("x\n"), 0o644)
	}
	cfg := config.Default()
	files, err := Scan(root, cfg.Index.Extensions, cfg.Index.ExcludeDirs, nil)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for p := range files {
		got = append(got, p)
	}
	sort.Strings(got)
	if want := []string{"LICENSE.md", "README", "notes.text", "sub/Changelog"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
