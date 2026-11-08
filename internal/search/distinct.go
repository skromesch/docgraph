package search

import (
	"fmt"
	"strings"

	"github.com/skromesch/docgraph/internal/store"
)

// Overfetch is how many candidates per result a section-distinct search
// fetches, so that collapsing parts of one section still fills k.
const Overfetch = 3

// DistinctSections keeps the best-ranked hit of each section (the parts of a
// split section are one section) and returns at most k hits, in order.
func DistinctSections(db *store.DB, hits []store.Hit, k int) ([]store.Hit, error) {
	if len(hits) == 0 {
		return hits, nil
	}
	marks := strings.TrimSuffix(strings.Repeat("?,", len(hits)), ",")
	args := make([]any, len(hits))
	for i, h := range hits {
		args[i] = h.Rowid
	}
	rows, err := db.Conn.Query("SELECT rowid, document_id, heading_path, chunk_index, part FROM chunks WHERE rowid IN ("+marks+")", args...)
	if err != nil {
		return nil, err
	}
	key := map[int64]string{}
	for rows.Next() {
		var rowid int64
		var doc, hp string
		var idx, part int
		if err := rows.Scan(&rowid, &doc, &hp, &idx, &part); err != nil {
			rows.Close()
			return nil, err
		}
		// parts 1..n of a section have consecutive chunk indexes
		key[rowid] = fmt.Sprintf("%s\x1f%s\x1f%d", doc, hp, idx-max(part-1, 0))
	}
	rows.Close()
	seen := map[string]bool{}
	out := make([]store.Hit, 0, k)
	for _, h := range hits {
		kk, ok := key[h.Rowid]
		if !ok || seen[kk] {
			continue
		}
		seen[kk] = true
		if out = append(out, h); len(out) == k {
			break
		}
	}
	return out, rows.Err()
}
