package search

import (
	"sort"
	"strings"

	"github.com/skromesch/docgraph/internal/config"
	"github.com/skromesch/docgraph/internal/store"
)

// Opts post-process a ranked candidate list before it is cut to k.
type Opts struct {
	Sections    bool               // one hit per section (see DistinctSections)
	PathWeights map[string]float64 // score multiplier by path prefix (see PathWeight)
}

func OptsFrom(c config.Search) Opts {
	return Opts{Sections: c.DedupSections, PathWeights: c.PathWeights}
}

// fetch is how many candidates to ask a retriever for to return k hits.
func (o Opts) fetch(k int) int {
	if o.Sections || len(o.PathWeights) > 0 {
		return k * Overfetch
	}
	return k
}

// PathWeight is the weight of the longest prefix of p in weights, or 1.
func PathWeight(weights map[string]float64, p string) float64 {
	w, best := 1.0, -1
	for prefix, v := range weights {
		if strings.HasPrefix(p, prefix) && len(prefix) > best {
			w, best = v, len(prefix)
		}
	}
	return w
}

// Apply reweights scores by path, re-sorts (stable: ties keep their order),
// collapses sections and cuts to k. Scores must be higher-is-better and
// positive for weights to demote (bm25 -score, cosine, RRF all are).
func (o Opts) Apply(db *store.DB, hits []store.Hit, k int) ([]store.Hit, error) {
	if len(o.PathWeights) > 0 && len(hits) > 0 {
		rows, err := db.ChunksByRowid(rowids(hits))
		if err != nil {
			return nil, err
		}
		hits = append([]store.Hit(nil), hits...)
		for i := range hits {
			if r, ok := rows[hits[i].Rowid]; ok {
				hits[i].Score *= PathWeight(o.PathWeights, r.DocumentPath)
			}
		}
		sort.SliceStable(hits, func(i, j int) bool { return hits[i].Score > hits[j].Score })
	}
	if o.Sections {
		return DistinctSections(db, hits, k)
	}
	return hits[:min(k, len(hits))], nil
}
