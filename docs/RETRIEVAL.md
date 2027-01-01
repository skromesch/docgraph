# Retrieval

There are three modes: `keyword` (BM25), `semantic` (vector) and `hybrid` (RRF fusion of both, the default).
Every mode returns chunks. A result carries the document path, heading path, line range, content, score and per-retriever ranks.

## BM25 (SQLite FTS5)

- **Index**: `chunks_fts(heading, heading_path, content)`, tokenizer `unicode61 remove_diacritics 2`. Matching is case- and accent-insensitive, so `resume` matches `résumé`.
- **Query construction** (`search.BuildMatchQuery`):
  1. Extract `\w+` words (Unicode) from the lowercased query.
  2. Drop words shorter than `min_term_len`.
  3. If `prefix_len > 0` and the word is longer than that, emit `"<first prefix_len chars>"*`. Otherwise emit `"<word>"`.
  4. De-duplicate while keeping order, then join with ` OR `.
  
  User input is never passed through as FTS5 syntax, so `OR`, `NOT`, `*` and quotes are treated as plain words.
- **Ranking**: `ORDER BY bm25(chunks_fts, w_heading, w_heading_path, w_content)` with defaults 5 / 3 / 1. bm25() is negative and lower is better, so the reported score is `-bm25`.

## Vector search (sqlite-vec)

1. Embed the query as `query: <text>` for e5 and L2-normalize it.
2. Run `SELECT rowid, distance FROM chunk_embeddings WHERE embedding MATCH ? AND k = ? ORDER BY distance`. The search is exact (brute force) with `distance_metric=cosine`.
3. Report `similarity = 1 - distance`.

## Hybrid: Reciprocal Rank Fusion

```
candidates_bm25   = BM25 top bm25_candidates   (30)
candidates_vector = vector top vector_candidates (30)

RRF(d) = Σ_r  w_r / (k + rank_r(d))      rank is 1-based; absent ⇒ no contribution
k = 60, w_bm25 = w_vector = 1     identifier query: w_bm25 = 5
```

- If an item appears more than once in one list, only its first (best) rank counts.
- **Ordering**: descending RRF score, then ascending best rank across retrievers, then the order of first appearance when scanning lists in the order bm25, vector. This is fully deterministic.
- The top `top_k` items are returned. `score` is the RRF score, and `ranks = {bm25: r, vector: r}` (0 = not retrieved).

**Identifier queries.** A query of one or two words that contains a name from code or configuration (`X-Company-Id`, `path_weights`, `maxUploadSize`, `--no-sync`) multiplies the BM25 weight by `search.rrf.identifier_bm25_weight` (5). Measured on 107 identifiers taken from the headings of the wiki below: section MRR rose from 0.761 to 0.811 with path weights and from 0.867 to 0.928 without. The expected sections are those with the identifier in their heading, which favours BM25's heading weight somewhat. Queries in sentences are not affected.

Raw BM25 and cosine values are never combined, because their scales are unrelated.

**Worked example** (k = 60): a chunk ranked bm25 #2 and vector #1 scores `1/62 + 1/61 = 0.03252`. A chunk ranked only bm25 #1 scores `1/61 = 0.01639`.

## After fusion: path weights and one hit per section

Each retriever's list (and the fused hybrid list) is post-processed before it is cut to `top_k`, on `3 × top_k` candidates:

1. **Path weights** (`search.path_weights`, empty by default): the score of a hit whose document path starts with a configured prefix is multiplied by its weight (longest prefix wins, otherwise 1), then the list is re-sorted (stable). This suits wikis where archived analyses or design drafts repeat the official pages: on the 52-query dataset below, `{archived analyses: 0.5, design docs: 0.85}` raised hybrid section MRR from 0.691 to 0.731 and R@10 from 0.827 to 0.904 with no query getting worse; in an agent benchmark (20 questions) answers scored the same and used 17% fewer tokens. The prefixes are specific to that wiki, which is why the default is empty.
2. **One hit per section** (`search.dedup_sections`, on by default): the parts of a split section count as one section; only the best-ranked part stays. Measured effect on ranking was neutral; it keeps the default `section` expansion from spending result slots on the same text.

## Expand: what a hit returns

The ranking works on chunks (≤ 480 tokens, the e5 window); `expand` only widens what is returned for each hit, it never changes the order:

| `expand` | Lines returned |
|---|---|
| `none` | the chunk |
| `section` (default) | every part of the chunk's section |
| `parent` | the section and its parent section's introduction |
| `neighbors` | the chunk and the chunks before and after it |

The text comes from the file's lines (for pandoc-converted documents, the converted Markdown), so `path:start-end` matches `read_document`. Overlapping or adjacent ranges of one document merge into one block that lists all its ranks. Each hit is cut to ~1500 tokens around its own lines before merging, and a response stops at ~8000 tokens; a cut block ends with `(truncated: read lines X-Y with read_document)`. A hit that is part of one very long line returns only that part when the whole line does not fit. If the file no longer matches the index, the hit falls back to the indexed text with a note.

On the 52-query dataset (hybrid, top 8), a whole expected section was in the response for 78.7% of queries with `none` and 85.1% with `section`, at about 1900 vs 2900 tokens per response; `parent` and `neighbors` added no coverage.

## Observed behaviour (a 332-file Hungarian wiki, 52-query dataset)

- Hybrid beats either retriever alone on every chunking variant. See [EVALUATION.md](EVALUATION.md).
- **Exact identifier queries** (`X-Company-Id`): BM25 places the right chunk at #1, but RRF can push it down to about #5 when the vector list does not contain it. Identifier queries therefore weight BM25 higher (see above); `mode=keyword` is still the most exact.
- **English queries** against Hungarian prose are dominated by generated English API reference pages.

## Confidence label

RRF scores only reflect rank, so the best hit always scores well, even when it is off-topic. Hybrid search output (CLI and MCP) therefore starts with a label based on two absolute signals of the top hit: its cosine similarity to the query, and whether BM25 and the vector search both rank it in their top 5.

| label | rule |
|---|---|
| `low` | the top hit is not among the vector candidates, or the best cosine < 0.83 |
| `high` | the best cosine ≥ 0.865 and both retrievers rank the top hit in their top 5 |
| `medium` | otherwise |

The low label tells the agent to rephrase, try the other language, or `grep` for a word stem before concluding that something is undocumented. Calibrated for `multilingual-e5-base` on 60 questions (8 unanswerable): all 19 `high` labels were right, and 7 of 8 unanswerable questions were labelled `low`. The thresholds live in `internal/search/signals.go`; re-calibrate them for another model.

## Related diagrams block

Text chunks crowd PlantUML/Mermaid chunks out of the fused list. Diagrams therefore get their own RRF over BM25 restricted to diagram documents and the vector pool (200 deep) filtered to diagram chunks. A diagram file is listed when its best chunk is in both lists with a cosine ≥ 0.80, at most 3 files, skipping files already in the results:

```
Related diagrams (PlantUML/Mermaid source, read with read_document):
[D1] Docs/sync.mmd:1-5 | Sync flow
```

On 14 diagram questions this raised the share where the right diagram is listed from 9 to 11.

## grep

The `grep` MCP tool complements search: it finds word parts and inflected forms (`synchroniz` → `synchronization`), codes and paths that whole-word BM25 misses, and answers "which documents mention X" with `files_only=true`.

- It reads the indexed files only, so `.docgraphignore` applies.
- Literal search is case-insensitive by default; patterns and files are NFC-normalized.
- Regexes use RE2. `\w \W \d \D \s \S` are rewritten to their Unicode forms, so Perl-style patterns written by an agent work as expected. Lookarounds and backreferences are not supported.
- Output is grouped by file as `line: text` (max 200 lines, lines cut at 200 characters); `files_only` lists up to 300 files with match counts.

A trigram FTS index was tested as a third RRF ranker for substring matches: section MRR dropped from 0.622 to 0.613 and document MRR from 0.745 to 0.722, while R@5 rose from 0.712 to 0.769. It was not adopted; `grep` covers that need on demand.

## Not adopted

| Idea | Result |
|---|---|
| Cross-encoder reranking (`BAAI/bge-reranker-v2-m3` over the RRF top 30) | section MRR 0.625 → 0.740 and R@1 0.558 → 0.673, but 1160 ms instead of 30 ms per query, and an agent benchmark showed no gain in answer quality. Exact identifiers lost ground (MRR 0.83 → 0.66). |
| Dropping Hungarian and English stop words from the BM25 query | Neutral: section MRR 0.716 → 0.718 on the 52 wiki questions, 0.623 → 0.617 on the questions of this repository, where as many got worse as better. |
| A higher vector weight for Hungarian sentences | 0.716 → 0.756 on the 52 wiki questions (×3) and 0.623 → 0.642 on this repository, but 0.491 → 0.475 on 26 diagram and relation questions that were not used to choose it. |
| Returning every chunk of a found document | The agent reads more with `read_document` when it needs to; results list the other sections of the file instead. |
| A separate graph/relations tool | On cross-document dependency questions, search + `grep(files_only)` scored the same as plain file tools, with fewer tokens. |
