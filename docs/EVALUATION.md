# Evaluation

`docgraph eval` measures retrieval quality on the project index against a labelled dataset.

## Dataset format

JSON array or JSONL. One case per line:

```json
{"id": "tenant-01",
 "query": "How does the backend decide which company's data a request works with?",
 "expected_documents": ["Docs/Multitenancy.md"],
 "expected_sections": ["Multitenancy > Resolving the current company per request"],
 "tags": ["en", "paraphrase"]}
```

- Paths are relative to the indexed root, in NFC.
- `expected_sections` is optional. A result counts at section level when its `heading_path` equals an expected section or is nested below one (`A > B > C` is inside `A > B`).
- Without sections, the case is judged at document level.
- `docgraph eval` warns about expected documents or sections that do not exist in the index.
- `tags` are free-form labels, copied into the `-o` JSON results for slicing.

## Metrics

Both are computed at two levels: **section** (primary) and **document**.

- **Recall@k** for k in {1, 3, 5, 10}: the fraction of queries with at least one relevant result in the top k.
- **MRR**: the mean of `1 / rank` of the first relevant result within the top 10. A query with no relevant result contributes 0.

## Running

```bash
docgraph eval DATASET                                    # keyword, semantic and hybrid
docgraph eval DATASET --modes hybrid --set search.rrf.k=20 --set search.bm25.prefix_len=5
docgraph eval DATASET --failures hybrid                  # misses (rank > 3) with their top-3 results
docgraph eval DATASET -o results.json                    # full per-query results
docgraph eval DATASET --expand all                       # response size and section coverage per expand mode
docgraph eval DATASET --set 'search.path_weights={"Archive/": 0.5}'
```

`--set` overrides any `search.*` setting for the run without touching the config file.

`--expand` (comma separated modes, or `all`) runs each query once at `--expand-top-k` (default 8, the MCP default) and reports, per search and expand mode, the response size in tokens (mean, median, max), **coverage** (the share of queries with `expected_sections` whose response holds the whole own text of an expected section) and the share of blocks cut by the size limit. Expansion does not change the ranking, so Recall@k and MRR are the same with any expand mode. Settings under `index.*` or `embedding.*` change the index itself: try them on a copy of the project.

## The dataset in this repository

`mise run eval` indexes the repository's own `docs/` folder into a temporary project and runs `eval/docgraph.jsonl`: 82 questions tagged `en`, `hu`, `cross` (the page with the answer is mostly in the other language only), `id` (exact identifiers) and `diagram`. Flags for `docgraph eval` go after `--`, and `DOCGRAPH_BIN` selects another build, so two versions can be compared on the same pages.

Use it to notice regressions, not to tune defaults: the corpus is small and tidy, and the pages and the questions come from the same author. One query is about 0.012 of any metric. When a page is added or a heading renamed, update the expected sections; the run warns about the ones that no longer exist.

## Results that shaped the defaults

Measured on a 332-file, mostly Hungarian Azure DevOps wiki with 52 queries (42 Hungarian, 6 English, 4 identifiers). One query is about 0.02 of any metric, so differences below about 0.04 are noise. Section level, MRR (R@1 in parentheses):

| Variant | keyword | semantic | hybrid |
|---|---|---|---|
| 700 / 1200 / 100 chunks | 0.457 (0.385) | 0.533 (0.442) | 0.570 (0.462) |
| **400 / 480 / 60 chunks (default)** | 0.450 (0.346) | 0.550 (0.442) | **0.625 (0.558)** |
| bm25 `prefix_len: 5` | 0.446 | — | 0.586 |
| bm25 `min_term_len: 3` | 0.448 | — | 0.579 |
| rrf `vector_weight: 2` | — | — | 0.566 |
| rrf `k: 20` | — | — | 0.567 |
| `min_section_tokens: 50` | 0.458 | 0.533 | 0.569 |

All variants except the default row use 700 / 1200 / 100 chunks. Document-level hybrid MRR with the default is 0.735.

**Findings**:
1. Hybrid is consistently better than either retriever alone.
2. Chunks that fit e5's 512-token window give the largest gain.
3. BM25 prefix matching, RRF k and weights, and merging small sections are all within noise.
4. Remaining misses: near-duplicate pages for the same topic, English queries hijacked by generated API reference pages, identifier queries where RRF demotes a BM25 #1, and a few genuine paraphrase misses.

## Agent benchmark

Retrieval metrics do not show whether an agent answers better. The same wiki was used for an A/B benchmark with Claude Code (`claude -p`): arm A had the DocGraph MCP tools, arm B only the built-in file tools (Read, Grep, Glob). A judge model scored answers 0–2 against reference passages.

| Question set | A score | A tokens | B score | B tokens |
|---|---|---|---|---|
| 20 text questions | 2.00 | 20.6k | 1.90 | 37.4k |
| 16 diagram questions | 1.94 | 24.2k | 1.94 | 48.8k |
| 10 cross-document dependency questions | 2.00 | 28.6k | 2.00 | 40.8k |

DocGraph answered at least as well with roughly half the tokens and fewer turns, and cited the expected documents more often on diagram questions (81% vs 56%).

### Shorter responses (2027-01-01)

An agent pays for a tool response again on every later step, and for the instructions and tool schemas on every step. Three changes were measured together: text for the best 3 blocks only and one line for the other hits, the 4 nearest sibling sections instead of the first 8, and shorter instructions and schemas. Same 20 text questions, model (`sonnet`), index and judge; one run per question.

| Mean per question | before | after |
|---|---|---|
| Score (0-2) | 2.00 | 2.00 |
| Total tokens | 21,867 | 16,464 (-25%) |
| New input tokens | 7,489 | 4,216 |
| Turns | 2.80 | 2.80 |
| Estimated API cost | $0.040 | $0.026 (-35%) |

19 of the 20 questions became cheaper. The mean saving is 5,400 tokens, 95% interval 3,100 to 7,700. The diagram and dependency questions were not repeated.

A first version of the shorter instructions left out that pages are written in two languages. Agents then searched in Hungarian only, and one question fell from 2 to 1 in all 5 runs. The sentence is back, and a test guards it. Rerun this benchmark after any change to the instructions: the retrieval metrics do not show such a loss.
