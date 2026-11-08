package convert

import (
	"encoding/base64"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/skromesch/docgraph/internal/testutil"
)

func convertMD(t *testing.T, md string) string {
	t.Helper()
	dir := t.TempDir()
	file := testutil.Docx(t, dir, "x.docx", md)
	pandoc, err := FindPandoc("")
	if err != nil {
		t.Fatal(err)
	}
	out, err := ToMarkdown(pandoc, file)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestDocxHeadingsAndTable(t *testing.T) {
	out := convertMD(t, "# Spec\n\n## Mezők\n\n| Név | Típus |\n|---|---|\n| ügyfélAzonosító | int |\n")
	squashed := regexp.MustCompile(` +`).ReplaceAllString(out, " ") // pandoc pads table columns
	for _, want := range []string{"# Spec\n", "## Mezők\n", "| ügyfélAzonosító | int |"} {
		if !strings.Contains(squashed, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
}

func TestDocxMergedCellTextSearchable(t *testing.T) {
	md := "+-------+-------+\n| A     | B     |\n+=======+=======+\n| összevontCella|\n+-------+-------+\n| c     | d     |\n+-------+-------+\n"
	if out := convertMD(t, md); !strings.Contains(out, "összevontCella") {
		t.Errorf("merged cell text lost:\n%s", out)
	}
}

func TestDocxImageAltOnly(t *testing.T) {
	png, _ := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==")
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.png"), png, 0o644)
	file := testutil.Docx(t, dir, "x.docx", "Szöveg előtte.\n\n![Architektúra ábra](a.png)\n")
	pandoc, _ := FindPandoc("")
	out, err := ToMarkdown(pandoc, file)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Architektúra ábra") || strings.Contains(out, "](") || strings.Contains(out, "<img") {
		t.Errorf("want alt text only:\n%s", out)
	}
}

func TestDocxCorruptFails(t *testing.T) {
	pandoc, err := FindPandoc("")
	if err != nil {
		t.Skip("pandoc not installed")
	}
	bad := filepath.Join(t.TempDir(), "bad.docx")
	os.WriteFile(bad, []byte("not a zip"), 0o644)
	if _, err := ToMarkdown(pandoc, bad); err == nil {
		t.Fatal("want error")
	}
}

func TestFindPandocConfigPath(t *testing.T) {
	if _, err := FindPandoc(filepath.Join(t.TempDir(), "nope")); !errors.Is(err, ErrNoPandoc) {
		t.Fatalf("got %v", err)
	}
}

func TestWarningText(t *testing.T) {
	w := Warning(3)
	if !strings.HasPrefix(w, "warning: 3 document(s) skipped (.docx, .pptx, .odt, .rtf, .epub, .html, .rst, .org need pandoc): pandoc not found. Install it (") ||
		!strings.HasSuffix(w, "or set convert.pandoc_path in .docgraph/config.yaml") {
		t.Errorf("got %q", w)
	}
}

func TestPaths(t *testing.T) {
	if got := Dir("/p/.docgraph/docgraph.db"); got != filepath.FromSlash("/p/.docgraph/converted") {
		t.Errorf("Dir: %s", got)
	}
	if got := Path("/c", "specs/Foo.docx"); got != filepath.FromSlash("/c/specs/Foo.docx.md") {
		t.Errorf("Path: %s", got)
	}
	if !Needed("a/B.DOCX") || !Needed("x.htm") || !Needed("d.PPTX") || Needed("a.md") || Needed("README") {
		t.Error("Needed")
	}
}

func TestTextFormatsKeepHeadings(t *testing.T) {
	pandoc, err := FindPandoc("")
	if err != nil {
		t.Skip("pandoc not installed")
	}
	dir := t.TempDir()
	for name, src := range map[string]string{
		"a.rst":  "Telepítés\n=========\n\nLépések\n-------\n\nfuttasd a parancsot\n",
		"a.org":  "* Telepítés\n** Lépések\nfuttasd a parancsot\n",
		"a.html": "<html><body><h1>Telepítés</h1><div class=\"x\"><h2>Lépések</h2><p>futtasd a <b>parancsot</b></p></div></body></html>",
	} {
		file := filepath.Join(dir, name)
		os.WriteFile(file, []byte(src), 0o644)
		out, err := ToMarkdown(pandoc, file)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for _, want := range []string{"# Telepítés\n", "## Lépések\n", "futtasd a"} {
			if !strings.Contains(out, want) {
				t.Errorf("%s: missing %q in:\n%s", name, want, out)
			}
		}
	}
}

func TestOdtViaPandoc(t *testing.T) {
	pandoc, err := FindPandoc("")
	if err != nil {
		t.Skip("pandoc not installed")
	}
	dir := t.TempDir()
	odt := filepath.Join(dir, "x.odt")
	cmd := exec.Command(pandoc, "-f", "markdown", "-o", odt)
	cmd.Stdin = strings.NewReader("# Spec\n\n## Mezők\n\nügyfélAzonosító\n")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, b)
	}
	out, err := ToMarkdown(pandoc, odt)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"# Spec\n", "## Mezők\n", "ügyfélAzonosító"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
}

func TestPptxSlidesBecomeSections(t *testing.T) {
	pandoc, err := FindPandoc("")
	if err != nil {
		t.Skip("pandoc not installed")
	}
	pptx := filepath.Join(t.TempDir(), "x.pptx")
	cmd := exec.Command(pandoc, "-f", "markdown", "-o", pptx)
	cmd.Stdin = strings.NewReader("# Bevezetés\n\nA rendszer célja.\n\n# Mezők\n\n| Név | Típus |\n|---|---|\n| ügyfélAzonosító | int |\n")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, b)
	}
	out, err := ToMarkdown(pandoc, pptx)
	if err != nil {
		t.Fatal(err)
	}
	squashed := regexp.MustCompile(` +`).ReplaceAllString(out, " ")
	for _, want := range []string{"## Bevezetés\n", "A rendszer célja.", "## Mezők\n", "| ügyfélAzonosító | int |"} {
		if !strings.Contains(squashed, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
}
