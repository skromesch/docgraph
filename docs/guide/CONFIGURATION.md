# Configuration reference

The settings live in `.docgraph/config.yaml`. A missing key keeps its default, so the file may hold only the lines you change. A list replaces the default list; it is not merged.

## When a change takes effect

| Changed | Needed |
|---|---|
| `search.*` | nothing for the CLI; restart the MCP server |
| `index.*` | `docgraph sync` |
| `embedding.model`, `embedding.passage_prefix`, switching to or from int8 | `docgraph index --rebuild` |
| `embedding.query_prefix`, `embedding.batch_size` | restart the MCP server |
| `convert.pandoc_path` | `docgraph sync`, and restart the MCP server |

## index

### target_tokens

Default 400. The parts of a long section are filled up to this size.

### max_tokens

Default 480. A section above this is split. The e5 model reads 512 tokens, header included; text beyond that would not influence the vector.

### overlap_tokens

Default 60. The last lines of one part are repeated at the start of the next, so that a sentence at the border is found from both sides. 0 turns it off.

### min_section_tokens

Default 0. Above zero, a subsection smaller than this is attached to the section above it. Useful for pages made of many one-line headings.

### extensions

The file types to read. An entry with a dot is a suffix; one without a dot, such as `README`, is a whole file name. Only types with a parser work: adding `.adoc` makes those files fail with `no parser for …`.

### ignore

Patterns in `.gitignore` syntax, applied before the `.docgraphignore` file. The default holds the instruction files of AI agents and Word's lock files. See [IGNORE-RULES.md](IGNORE-RULES.md).

### exclude_dirs

Folder names that are never entered, at any depth: `.git`, `.docgraph`, `.venv`, `node_modules`, `__pycache__`.

## embedding

### model

Default `intfloat/multilingual-e5-base`. It is the only model `docgraph model pull` can download, and the confidence thresholds were measured with it.

### backend

`onnx-fp16` (default, 555 MB), `onnx` (fp32, 1.1 GB, same results) or `onnx-int8` (no download available; the file has to be placed in the model folder by hand).

### batch_size

Default 32. The number of chunks the model processes at once. Lower it when indexing runs out of memory.

### query_prefix

`null` takes the prefix the model expects (`query: ` for e5).

### passage_prefix

`null` takes the prefix the model expects (`passage: ` for e5).

## search

### mode

Default `hybrid`. The mode of `docgraph search` without `-m`. The MCP server does not read it: there the agent chooses, and the default is hybrid.

### top_k

Default 10, for the command line. The MCP `search` tool has its own default, 8.

### full_hits

Default 3. How many blocks of an MCP search come with their text; the rest is one line each, which saves tokens. 0 returns the text of all of them. It does not affect the command line or `expand=none`.

### bm25_candidates

Default 30. How many keyword hits enter the fusion.

### vector_candidates

Default 30. How many vector hits enter the fusion, and how deep the confidence label looks for the top hit.

### dedup_sections

Default `true`. Parts of one long section count as one result. With `false` they can fill several places.

### path_weights

Default empty. Multiplies the score of documents by path prefix, and the longest matching prefix wins:

```yaml
search:
  path_weights:
    "Archive/": 0.5
    "Drafts/": 0.85
```

Use it for folders that repeat the official pages: outdated copies stay searchable but rank lower.

### bm25

`heading_weight` (5), `heading_path_weight` (3) and `content_weight` (1) say how much a word counts in the heading, in the headings above it and in the text. `prefix_len` above zero compares only the first characters of longer words, a rough replacement for stemming. `min_term_len` drops shorter query words.

### rrf

`k` (60) flattens the difference between ranks; `bm25_weight` and `vector_weight` (1 and 1) shift the balance between the two lists. `identifier_bm25_weight` (5) multiplies `bm25_weight` when the query is an identifier; 1 turns that off.

## convert

### pandoc_path

Default empty: `pandoc` is searched on `PATH`. Set the full path when the MCP client starts the server with a shorter `PATH` than your shell.

## Environment variables

| Variable | Meaning |
|---|---|
| `DOCGRAPH_MODEL_DIR` | folder that holds the models, in place of `~/.cache/docgraph/onnx` |
| `DOCGRAPH_LIB_DIR` | folder of the ONNX Runtime library, in place of `~/.cache/docgraph/lib` |
| `ONNXRUNTIME_LIB` | full path of the library file; wins over every other location |
| `DOCGRAPH_PLAIN` | any value: the menu uses plain numbered prompts |
