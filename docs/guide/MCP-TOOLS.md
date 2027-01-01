# MCP tools

The server offers four read-only tools. All of them return plain text, and all of them see the indexed files only.

## search

| Parameter | Default | Meaning |
|---|---|---|
| `query` | | a question or an identifier |
| `mode` | hybrid | `hybrid`, `keyword` or `semantic` |
| `top_k` | 8 | number of sections, at most 20 |
| `expand` | section | `none`, `section`, `parent` or `neighbors` |

A block starts with its ranks and its place, `[1] Docs/Api.md:10-24`, followed by the heading path and the text. The first three blocks come with their text; the other hits follow as one line each (`[4] Docs/Api.md:30-41 | API > Errors`), to be read with `read_document`. `search.full_hits` changes the number, and `expand=none` returns the text of every hit. The first block of each file also names the four nearest other sections of that file with their lines. One block is at most about 1500 tokens, and the whole response about 8000.

A hybrid response starts with a confidence line. When it is missing, the answer came from keyword search alone: the model is absent or still loading.

## read_document

Returns a file, or the lines from `start_line` to `end_line`. One call gives at most 400 lines and then names the line to continue with. For a Word or PowerPoint file the lines are those of the converted Markdown.

## list_documents

Lists `path | title | sections`, at most 300 lines. `path_glob` narrows it; `*` also matches the slash, so `Docs/*` includes subfolders.

## grep

Finds lines with a literal fragment, or with an RE2 expression when `regex` is true. It matches inside words, which the search tool does not. `files_only` returns every matching file with a count, which answers "what depends on this table?". Lookaheads and backreferences are not available.

## Choosing a tool

| Task | Tool |
|---|---|
| a question in natural language | `search` |
| an exact code, endpoint or table name | `search` with `mode=keyword`, or `grep` |
| every document that mentions something | `grep` with `files_only` |
| more context around a hit | `read_document` |
| an overview of a folder | `list_documents` |

## Automatic sync

Before a tool call the server compares the size and time of each file with the index, at most once every 5 seconds, and processes the differences first. After a large change, such as a branch switch, the first call waits until the new text is embedded. Run `docgraph sync` beforehand to avoid the delay.

## Start-up

The server answers the client at once and loads the model in the background. A hybrid search that arrives earlier waits up to 90 seconds for it, then falls back to keywords.
