// Package index is the indexing pipeline: scan -> diff by hash -> parse ->
// chunk -> store (-> embed).
package index

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-git/go-git/v5/plumbing/format/gitignore"
	"golang.org/x/text/unicode/norm"

	"github.com/skromesch/docgraph/internal/parse"
)

const IgnoreFile = ".docgraphignore"

// Ignore matches gitignore-style patterns: config patterns first, then
// <root>/.docgraphignore; the last matching pattern wins.
type Ignore struct {
	m     gitignore.Matcher
	ps    []gitignore.Pattern
	lines []string // source line of each pattern in ps
}

func LoadIgnore(root string, patterns []string) Ignore {
	lines := append([]string{}, patterns...)
	if data, err := os.ReadFile(filepath.Join(root, IgnoreFile)); err == nil {
		text := strings.TrimPrefix(string(data), "\ufeff")
		lines = append(lines, strings.Split(strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n"), "\n")...)
	}
	return NewIgnore(lines)
}

// NewIgnore builds a matcher from pattern lines (comments and blanks are skipped).
func NewIgnore(lines []string) Ignore {
	var ps []gitignore.Pattern
	var src []string
	for _, l := range lines {
		l = norm.NFC.String(l)
		t := strings.TrimSpace(l)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		ps = append(ps, gitignore.ParsePattern(l, nil))
		src = append(src, t)
	}
	return Ignore{gitignore.NewMatcher(ps), ps, src}
}

// MatchPattern is Match that also names the deciding pattern line.
func (ig Ignore) MatchPattern(rel string, isDir bool) (string, bool) {
	parts := strings.Split(rel, "/")
	for i := len(ig.ps) - 1; i >= 0; i-- { // last match wins
		switch ig.ps[i].Match(parts, isDir) {
		case gitignore.Exclude:
			return ig.lines[i], true
		case gitignore.Include:
			return "", false
		}
	}
	return "", false
}

// Match reports whether rel (NFC, "/"-separated, relative to the root) is ignored.
func (ig Ignore) Match(rel string, isDir bool) bool {
	return ig.m.Match(strings.Split(rel, "/"), isDir)
}

// Scan returns {document path: file on disk} for supported, non-ignored files.
// Document paths are relative POSIX paths in Unicode NFC (macOS reports NFD).
// Ignored directories are pruned, so their files cannot be re-included (as in git).
func Scan(root string, extensions, excludeDirs, ignore []string) (map[string]string, error) {
	files, _, err := scanIgnore(root, extensions, excludeDirs, LoadIgnore(root, ignore))
	return files, err
}

// scanWith scans with exactly these pattern lines (the file on disk is not read).
func scanWith(root string, extensions, excludeDirs, lines []string) (map[string]string, error) {
	files, _, err := scanIgnore(root, extensions, excludeDirs, NewIgnore(lines))
	return files, err
}

// scanIgnore also returns the entries that exist but cannot be read (document
// path -> error): what the index holds below them is unknown, not deleted.
func scanIgnore(root string, extensions, excludeDirs []string, ig Ignore) (map[string]string, map[string]error, error) {
	exts := map[string]bool{}
	for _, e := range extensions {
		exts[strings.ToLower(e)] = true
	}
	excluded := map[string]bool{}
	for _, d := range excludeDirs {
		excluded[norm.NFC.String(d)] = true
	}
	out := map[string]string{}
	unreadable := map[string]error{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if p == root {
			return err // without the root there is nothing to compare the index with
		}
		relOS, _ := filepath.Rel(root, p)
		rel := norm.NFC.String(filepath.ToSlash(relOS))
		if err != nil {
			if !errors.Is(err, fs.ErrNotExist) { // not removed while scanning
				unreadable[rel] = err
			}
			return nil
		}
		if d.IsDir() {
			if excluded[norm.NFC.String(d.Name())] || ig.Match(rel, true) {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() && d.Type()&fs.ModeSymlink == 0 {
			return nil
		}
		if exts[parse.Key(d.Name())] && !ig.Match(rel, false) {
			out[rel] = p
		}
		return nil
	})
	return out, unreadable, err
}
