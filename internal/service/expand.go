package service

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/skromesch/docgraph/internal/chunk"
	"github.com/skromesch/docgraph/internal/model"
	"github.com/skromesch/docgraph/internal/parse"
	"github.com/skromesch/docgraph/internal/textutil"
)

// Expand modes: what a search hit returns in place of its chunk. See
// docs/superpowers/specs/2026-11-08-search-expand-design.md.
const (
	ExpandNone      = "none"      // the chunk
	ExpandSection   = "section"   // every part of the chunk's section
	ExpandParent    = "parent"    // the section plus its parent's intro
	ExpandNeighbors = "neighbors" // the chunk and the chunks before and after it

	MaxExpandTokens   = 1500 // per block
	MaxResponseTokens = 8000 // all blocks of one search
	starvedLines      = 5    // lines a hit keeps once the response budget is spent
)

var ExpandModes = []string{ExpandNone, ExpandSection, ExpandParent, ExpandNeighbors}

// span is a line range of a document, with the 1-based search ranks it serves.
type span struct {
	doc        string
	start, end int
	full       [2]int // the expanded range before budgeting
	ranks      []int
	section    string // heading path of the best-ranked hit
	hitStart   int    // lines of the best-ranked hit: always kept when truncating
	hitEnd     int
	// fixed is the indexed text, shown in place of the file's lines (never merged):
	// the file no longer matches the index, or the hit is part of a huge line.
	fixed string
	note  string // why fixed is shown
	// part is the indexed text of a hit that covers only part of its lines (a split
	// long line): shown when the whole lines do not fit the budget.
	part string
}

type docChunk struct {
	id, headingPath string
	parent          *string
	part            int
	start, end      int
}

// expandCache holds per-document chunk lists and file lines for one search.
type expandCache struct {
	s      *Service
	chunks map[string][]docChunk
	lines  map[string][]string
}

func (c *expandCache) docChunks(doc string) []docChunk {
	if cs, ok := c.chunks[doc]; ok {
		return cs
	}
	var cs []docChunk
	rows, err := c.s.DB.Conn.Query("SELECT c.id, c.heading_path, c.parent_chunk_id, c.part, c.start_line, c.end_line "+
		"FROM chunks c JOIN documents d ON d.id = c.document_id WHERE d.path = ? ORDER BY c.chunk_index", doc)
	if err == nil {
		for rows.Next() {
			var dc docChunk
			if rows.Scan(&dc.id, &dc.headingPath, &dc.parent, &dc.part, &dc.start, &dc.end) == nil {
				cs = append(cs, dc)
			}
		}
		rows.Close()
	}
	c.chunks[doc] = cs
	return cs
}

// docLines is the text read_document serves, or nil when it cannot be read.
func (c *expandCache) docLines(doc string) []string {
	if ls, ok := c.lines[doc]; ok {
		return ls
	}
	var ls []string
	if raw, err := c.s.contentFor(doc); err == nil {
		ls = textutil.SplitLines(textutil.DecodeFile(raw))
	}
	c.lines[doc] = ls
	return ls
}

// sectionOf is the index range [i, j] of the parts of chunk k's section.
func sectionOf(cs []docChunk, k int) (int, int) {
	i, j := k, k
	for i > 0 && cs[i].part > 1 && cs[i-1].headingPath == cs[i].headingPath {
		i--
	}
	for j+1 < len(cs) && cs[j+1].part == cs[j].part+1 && cs[j+1].part > 1 && cs[j+1].headingPath == cs[j].headingPath {
		j++
	}
	return i, j
}

// ranges are the line ranges a hit expands to (a parent intro may be a
// separate range before the section).
func (c *expandCache) ranges(r model.SearchResult, mode string) [][2]int {
	hit := [][2]int{{r.StartLine, r.EndLine}}
	if mode == ExpandNone {
		return hit
	}
	cs := c.docChunks(r.DocumentPath)
	k := slices.IndexFunc(cs, func(d docChunk) bool { return d.id == r.ChunkID })
	if k < 0 {
		return hit
	}
	if mode == ExpandNeighbors {
		return [][2]int{{cs[max(0, k-1)].start, cs[min(len(cs)-1, k+1)].end}}
	}
	i, j := sectionOf(cs, k)
	out := [][2]int{{cs[i].start, cs[j].end}}
	if mode == ExpandParent && cs[i].parent != nil {
		if p := slices.IndexFunc(cs, func(d docChunk) bool { return d.id == *cs[i].parent }); p >= 0 {
			pi, pj := sectionOf(cs, p)
			intro := [2]int{cs[pi].start, cs[pj].end}
			if blankBetween(c.docLines(r.DocumentPath), intro[1], out[0][0]) {
				return [][2]int{{intro[0], out[0][1]}}
			}
			out = append([][2]int{intro}, out...)
		}
	}
	return out
}

// sameText reports whether a chunk's content is these file lines. Blank lines
// (and markers such as [[_TOC_]], blank in the index) are not compared: a split
// part joins its paragraph blocks with exactly one.
func sameText(lines []string, content string) bool {
	text := func(ls []string) []string {
		return slices.DeleteFunc(slices.Clone(ls), func(l string) bool { return strings.TrimSpace(l) == "" || parse.IsNoise(l) })
	}
	return slices.Equal(text(lines), text(strings.Split(content, "\n")))
}

// partOf reports whether a chunk's content is a word run of these file lines:
// the chunker splits a line over max_tokens between words.
func partOf(lines []string, content string) bool {
	words := func(s string) string { return " " + strings.Join(strings.Fields(s), " ") + " " }
	return strings.Contains(words(strings.Join(lines, "\n")), words(content))
}

func truncatedNote(r [2]int) string {
	return fmt.Sprintf("(truncated: read lines %d-%d with read_document)", r[0], r[1])
}

// blankBetween reports whether only blank lines lie between lines a and b.
func blankBetween(ls []string, a, b int) bool {
	for i := a + 1; i < b; i++ {
		if strings.TrimSpace(ls[i-1]) != "" {
			return false
		}
	}
	return a < b
}

// expandResults turns ranked hits into blocks in rank order: each hit's range is
// fitted to MaxExpandTokens around the hit first, then overlapping ones merge,
// so a merged block keeps every hit it names.
func (s *Service) expandResults(results []model.SearchResult, mode string) []span {
	if s.counter == nil {
		s.counter = chunk.GetCounter(s.Cfg.Embedding.Model)
	}
	c := &expandCache{s: s, chunks: map[string][]docChunk{}, lines: map[string][]string{}}
	var spans []span
	for _, r := range results {
		sp := span{doc: r.DocumentPath, ranks: []int{r.Rank}, section: r.HeadingPath, hitStart: r.StartLine, hitEnd: r.EndLine}
		ls := c.docLines(r.DocumentPath)
		same := ls != nil && r.EndLine <= len(ls) && sameText(ls[r.StartLine-1:r.EndLine], r.Content)
		if !same && (ls == nil || r.EndLine > len(ls) || !partOf(ls[r.StartLine-1:r.EndLine], r.Content)) {
			sp.start, sp.end, sp.fixed = r.StartLine, r.EndLine, r.Content
			sp.note = "(the file changed since indexing: showing the indexed text)"
			sp.full = [2]int{sp.start, sp.end}
			spans = append(spans, sp)
			continue
		}
		for _, rg := range c.ranges(r, mode) {
			sp.full = [2]int{rg[0], min(rg[1], len(ls))}
			sp.part = ""
			if !same && sp.full[0] <= r.StartLine && r.EndLine <= sp.full[1] {
				if s.counter(strings.Join(ls[sp.full[0]-1:sp.full[1]], "\n")) > MaxExpandTokens {
					big := sp
					big.start, big.end, big.fixed, big.note = r.StartLine, r.EndLine, r.Content, truncatedNote(sp.full)
					spans = append(spans, big)
					continue
				}
				sp.part = r.Content
			}
			sp.start, sp.end = sp.full[0], sp.full[1]
			sp.start, sp.end = s.fit(ls, sp, MaxExpandTokens)
			spans = append(spans, sp)
		}
	}
	return mergeSpans(spans)
}

// mergeSpans joins overlapping or adjacent ranges of a document (fixed texts
// stay apart); a merged block takes the place of its best rank.
func mergeSpans(spans []span) []span {
	byDoc := map[string][]span{}
	var order []string
	for _, sp := range spans {
		if _, ok := byDoc[sp.doc]; !ok {
			order = append(order, sp.doc)
		}
		byDoc[sp.doc] = append(byDoc[sp.doc], sp)
	}
	var out []span
	for _, doc := range order {
		ss := byDoc[doc]
		sort.SliceStable(ss, func(i, j int) bool { return ss[i].start < ss[j].start })
		var cur *span
		for _, sp := range ss {
			if cur != nil && cur.fixed == "" && sp.fixed == "" && sp.start <= cur.end+1 {
				cur.end = max(cur.end, sp.end)
				cur.full = [2]int{min(cur.full[0], sp.full[0]), max(cur.full[1], sp.full[1])}
				if sp.ranks[0] < cur.ranks[0] {
					cur.section, cur.hitStart, cur.hitEnd, cur.part = sp.section, sp.hitStart, sp.hitEnd, sp.part
				}
				cur.ranks = append(cur.ranks, sp.ranks...)
				continue
			}
			out = append(out, sp)
			cur = &out[len(out)-1]
		}
	}
	for i := range out {
		slices.Sort(out[i].ranks)
		out[i].ranks = slices.Compact(out[i].ranks)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].ranks[0] < out[j].ranks[0] })
	return out
}

// Block is one expanded search result: one or more hits (Ranks, best first)
// of a document, as the lines Start..End of what read_document serves.
type Block struct {
	Ranks      []int
	Path       string
	Start, End int
	Section    string // heading path of the best-ranked hit
	Text       string
	Note       string // truncation or stale-file notice, or ""
	Tokens     int    // of Text
}

func rankList(ranks []int) string {
	out := make([]string, len(ranks))
	for i, r := range ranks {
		out[i] = fmt.Sprint(r)
	}
	return strings.Join(out, ", ")
}

// pointer names a span in one line, without its text.
func (sp span) pointer() string {
	return fmt.Sprintf("[%s] %s:%d-%d | %s", rankList(sp.ranks), sp.doc, sp.full[0], sp.full[1], sp.section)
}

func (b Block) String() string {
	out := fmt.Sprintf("[%s] %s:%d-%d\nSection: %s\n\n%s", rankList(b.Ranks), b.Path, b.Start, b.End, b.Section, b.Text)
	if b.Note != "" {
		out += "\n\n" + b.Note
	}
	return out
}

// Expand turns ranked results into blocks (mode: one of ExpandModes). It does
// not lock: for single-threaded callers such as the CLI.
func (s *Service) Expand(results []model.SearchResult, mode string) []Block {
	return s.renderSpans(s.expandResults(results, mode))
}

// renderSpans cuts the blocks' text within the response budget.
func (s *Service) renderSpans(spans []span) []Block {
	c := &expandCache{s: s, lines: map[string][]string{}}
	left := MaxResponseTokens
	blocks := make([]Block, 0, len(spans))
	for _, sp := range spans {
		b := Block{Ranks: sp.ranks, Path: sp.doc, Start: sp.start, End: sp.end, Section: sp.section}
		switch {
		case sp.fixed != "":
			b.Text, b.Note = strings.TrimSpace(sp.fixed), sp.note
		case sp.part != "" && s.counter(strings.Join(c.docLines(sp.doc)[sp.start-1:sp.end], "\n")) > left:
			b.Start, b.End = sp.hitStart, sp.hitEnd
			b.Text, b.Note = strings.TrimSpace(sp.part), truncatedNote(sp.full)
		default:
			b.Start, b.End = s.fit(c.docLines(sp.doc), sp, left)
			b.Text = strings.Trim(strings.Join(c.docLines(sp.doc)[b.Start-1:b.End], "\n"), "\n")
			if b.Start > sp.full[0] || b.End < sp.full[1] {
				b.Note = truncatedNote(sp.full)
			}
		}
		b.Tokens = s.counter(b.Text)
		left -= b.Tokens
		blocks = append(blocks, b)
	}
	return blocks
}

// fit shrinks a span to budget tokens around its hit lines (its first line
// when the hit lies outside, as for a parent intro), growing one line at a time
// up and down; once the budget is spent, the hit keeps a few lines.
func (s *Service) fit(lines []string, sp span, budget int) (int, int) {
	if s.counter(strings.Join(lines[sp.start-1:sp.end], "\n")) <= budget {
		return sp.start, sp.end
	}
	a, b := sp.hitStart, sp.hitEnd
	if a < sp.start || b > sp.end {
		a, b = sp.start, sp.start
	}
	used := s.counter(strings.Join(lines[a-1:b], "\n"))
	if used > budget {
		return a, min(b, a+starvedLines-1)
	}
	for grew := true; grew; {
		grew = false
		if a > sp.start {
			if t := s.counter(lines[a-2]); used+t <= budget {
				a, used, grew = a-1, used+t, true
			}
		}
		if b < sp.end {
			if t := s.counter(lines[b]); used+t <= budget {
				b, used, grew = b+1, used+t, true
			}
		}
	}
	return a, b
}
