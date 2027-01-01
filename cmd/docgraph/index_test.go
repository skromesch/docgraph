package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/skromesch/docgraph/internal/config"
	"github.com/skromesch/docgraph/internal/store"
)

func runIndex(args ...string) error {
	cmd := indexCmd()
	cmd.SilenceUsage, cmd.SilenceErrors = true, true
	cmd.SetArgs(args)
	return cmd.Execute()
}

func documents(t *testing.T) int {
	t.Helper()
	db, err := store.Open(config.DBPath("."))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	docs, err := db.Documents()
	if err != nil {
		t.Fatal(err)
	}
	return len(docs)
}

func project(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
	if _, err := config.Save(".", config.Default()); err != nil {
		t.Fatal(err)
	}
	os.Mkdir("docs", 0o755)
	os.WriteFile("docs/a.md", []byte("# A\n\ntext\n"), 0o644)
}

func TestIndexRejectsMissingDirectory(t *testing.T) {
	project(t)
	if runIndex("--no-embed", "typo") == nil {
		t.Error("a missing directory was accepted")
	}
	if err := runIndex("--no-embed", "docs"); err != nil {
		t.Errorf("the right directory is refused after a typo: %v", err)
	}
}

func TestFailedRebuildKeepsTheIndex(t *testing.T) {
	project(t)
	if err := runIndex("--no-embed", "docs"); err != nil {
		t.Fatal(err)
	}
	if runIndex("--rebuild", "--no-embed", "typo") == nil {
		t.Error("a missing directory was accepted")
	}
	t.Setenv("DOCGRAPH_MODEL_DIR", t.TempDir()) // the model cannot be loaded
	if runIndex("--rebuild", "docs") == nil {
		t.Error("expected a model error")
	}
	if n := documents(t); n != 1 {
		t.Errorf("%d documents after failed rebuilds, want 1", n)
	}
}

func TestStableExePrefersTheSymlinkOnPath(t *testing.T) {
	dir, _ := filepath.EvalSymlinks(t.TempDir())
	real, bin := filepath.Join(dir, "0.4.0", "docgraph"), filepath.Join(dir, "bin")
	os.MkdirAll(filepath.Dir(real), 0o755)
	os.Mkdir(bin, 0o755)
	os.WriteFile(real, []byte("#!/bin/sh\n"), 0o755)
	link := filepath.Join(bin, "docgraph")
	if err := os.Symlink(real, link); err != nil {
		t.Skip(err)
	}
	t.Setenv("PATH", bin)
	if got := stableExe(real); got != link {
		t.Errorf("got %s, want %s", got, link)
	}
	other := filepath.Join(dir, "other")
	os.WriteFile(other, []byte("x"), 0o755)
	if got := stableExe(other); got != other { // PATH has a different binary
		t.Errorf("got %s, want %s", got, other)
	}
}
