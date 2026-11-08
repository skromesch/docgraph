// Package convert turns documents pandoc can read (Word, PowerPoint, OpenDocument, RTF,
// EPUB, HTML, reStructuredText, Org) into hidden Markdown, so the Markdown
// parser can index them. The converted files live under
// .docgraph/converted/ and are never part of the documentation folder.
package convert

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

// Timeout bounds one pandoc run.
const Timeout = 60 * time.Second

var ErrNoPandoc = errors.New("pandoc not found")

// FindPandoc returns cfgPath when it names an existing file, otherwise pandoc
// from PATH. An empty cfgPath means PATH only.
func FindPandoc(cfgPath string) (string, error) {
	if cfgPath != "" {
		if st, err := os.Stat(cfgPath); err != nil || st.IsDir() {
			return "", fmt.Errorf("%w at %s", ErrNoPandoc, cfgPath)
		}
		return cfgPath, nil
	}
	p, err := exec.LookPath("pandoc")
	if err != nil {
		return "", ErrNoPandoc
	}
	return p, nil
}

var (
	imageRE = regexp.MustCompile(`!\[([^\]]*)\]\([^)]*\)(\{[^}]*\})?`)
	imgTag  = regexp.MustCompile(`<img\b[^>]*?(?:alt="([^"]*)")?[^>]*>`)
)

// Formats maps a converted suffix to its pandoc reader.
var Formats = map[string]string{
	".docx": "docx", ".pptx": "pptx", ".odt": "odt", ".rtf": "rtf", ".epub": "epub",
	".html": "html", ".htm": "html", ".rst": "rst", ".org": "org",
}

// Format is the pandoc reader for a document path, or "" when it is not converted.
func Format(rel string) string { return Formats[strings.ToLower(filepath.Ext(rel))] }

// Needed reports whether a document path is indexed through pandoc.
func Needed(rel string) bool { return Format(rel) != "" }

// ToMarkdown converts a file to GitHub-flavored Markdown with LF line ends.
// Images keep only their alt text (an image without one is dropped).
func ToMarkdown(pandoc, file string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), Timeout)
	defer cancel()
	var stderr strings.Builder
	cmd := exec.CommandContext(ctx, pandoc, "-f", Format(file), "-t", "gfm-raw_html", "--wrap=none", file)
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		msg, _, _ := strings.Cut(strings.TrimSpace(stderr.String()), "\n")
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("pandoc: %s", msg)
	}
	text := strings.ReplaceAll(string(out), "\r\n", "\n")
	text = imageRE.ReplaceAllString(text, "$1")
	return imgTag.ReplaceAllString(text, "$1"), nil
}

// Dir is the converted-files folder next to the database.
func Dir(dbPath string) string { return filepath.Join(filepath.Dir(dbPath), "converted") }

// Path is the hidden Markdown file for a document path.
func Path(dir, rel string) string { return filepath.Join(dir, filepath.FromSlash(rel)+".md") }

// InstallHint is the install command for this OS.
func InstallHint() string {
	switch runtime.GOOS {
	case "darwin":
		return "macOS: brew install pandoc"
	case "linux":
		return "Debian/Ubuntu: sudo apt install pandoc"
	}
	return "see https://pandoc.org/installing.html"
}

// Warning is the one-line notice for n documents skipped for lack of pandoc.
func Warning(n int) string {
	return fmt.Sprintf("warning: %d document(s) skipped (.docx, .pptx, .odt, .rtf, .epub, .html, .rst, .org need pandoc): pandoc not found. Install it (%s) or set convert.pandoc_path in .docgraph/config.yaml",
		n, InstallHint())
}

// Write stores converted text atomically (temp file + rename).
func Write(path, text string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	_, werr := tmp.WriteString(text)
	if cerr := tmp.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		os.Remove(tmp.Name())
		return werr
	}
	return os.Rename(tmp.Name(), path)
}
