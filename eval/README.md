# Retrieval baseline

`docgraph.jsonl` holds 82 questions about `../docs`. Run them with `mise run eval`; the format is described in [docs/EVALUATION.md](../docs/EVALUATION.md). This file is outside `docs/` so that it is not part of what is measured.

Section level, multilingual-e5-base fp16, default settings (2027-01-01):

| Mode | R@1 | R@3 | R@5 | R@10 | MRR |
|---|---|---|---|---|---|
| keyword | 0.415 | 0.524 | 0.622 | 0.707 | 0.501 |
| semantic | 0.549 | 0.744 | 0.842 | 0.878 | 0.664 |
| hybrid | 0.549 | 0.695 | 0.720 | 0.768 | 0.625 |

MRR by tag:

| Tag | Questions | keyword | semantic | hybrid |
|---|---|---|---|---|
| `en` | 31 | 0.540 | 0.680 | 0.737 |
| `hu` | 23 | 0.464 | 0.796 | 0.597 |
| `cross` | 13 | 0.088 | 0.218 | 0.103 |
| `id` | 11 | 0.955 | 0.818 | 0.939 |
| `diagram` | 4 | 0.500 | 0.800 | 0.750 |

Hybrid loses to semantic search on Hungarian and cross-language questions here. On the larger wiki of docs/EVALUATION.md hybrid was the best mode, so check a change to the fusion on both. What was tried is listed under "Not adopted" in docs/RETRIEVAL.md.
