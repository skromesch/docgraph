# Command line reference

Every command except `init` and `model` looks for `.docgraph/` in the working directory and then in its parents, like git. `docgraph` without arguments opens the interactive menu in a terminal and prints the help otherwise.

## docgraph init

Creates `.docgraph/config.yaml` with the default settings, and an empty database, in the working directory. An existing config file is left alone unless `--force` is given.

## docgraph index

`docgraph index DIRECTORY` reads every supported file below the folder, hashes it, and processes the new and changed ones.

| Flag | Meaning |
|---|---|
| `--no-embed` | store the text only; keyword search works, a later run computes the vectors |
| `--rebuild` | drop the database and start over |

A project has one indexed folder. Indexing another one is refused until `--rebuild` is given. The folder and the model are checked before the old database is removed.

## docgraph sync

Repeats the last `index` on the same folder, but skips files whose size and modification time are unchanged without opening them. The model is loaded only when something needs a vector, so a run with nothing to do takes milliseconds. `--no-embed` leaves the vectors for later.

## docgraph search

`docgraph search QUERY` prints ranked sections.

| Flag | Meaning |
|---|---|
| `-m`, `--mode` | `keyword`, `semantic` or `hybrid`; the default is `search.mode` |
| `-k`, `--top-k` | number of results; the default is `search.top_k` |
| `-e`, `--expand` | `none`, `section`, `parent` or `neighbors` |
| `--preview N` | cut each text to N characters; 0 prints all of it |

The command does not sync first: run `docgraph sync` after editing files. The score line shows the rank each retriever gave to the hit, for example `(bm25 #4, vector #1)`; a dash means that retriever did not return it.

## docgraph stats

Prints the number of documents by type, chunks, chunks with a vector, token statistics and the embedding model. When `chunks_embedded` is lower than `chunks`, some text is reachable by keyword only.

`docgraph stats --unindexed` lists the files that were left out, each with a reason:

| Reason | What to do |
|---|---|
| `extension` | the type is not in `index.extensions` |
| `ignored: <pattern>` | the named ignore rule matches |
| `excluded dir` | the folder is in `index.exclude_dirs` |
| `pandoc missing` | install pandoc |
| `not indexed (failed or pending sync)` | run `docgraph sync` and read its errors |

## docgraph mcp

Serves the MCP protocol on standard input and output. Clients start it; there is no need to run it by hand.

| Flag | Meaning |
|---|---|
| `-p`, `--project DIR` | the project folder; needed when the client starts the server elsewhere |
| `--keyword-only` | never load the model: less memory, no semantic search |
| `--no-sync` | do not look for changed files before a tool call |

## docgraph eval

Measures retrieval against a labelled dataset. See [EVALUATION.md](../EVALUATION.md).

## docgraph configure

The interactive menu (also `docgraph menu`): project setup, ignore rules with a preview, model download, pandoc path, a trial search and the registration with Claude Code. `--plain` replaces the full-screen prompts with numbered ones, for screen readers and simple terminals; `DOCGRAPH_PLAIN=1` does the same.

## docgraph model

`docgraph model status` shows where the model and the ONNX Runtime library are. `docgraph model pull` downloads what is missing.
