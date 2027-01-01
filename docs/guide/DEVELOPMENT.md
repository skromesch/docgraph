# Development guide

## Building

`mise run build` writes `bin/docgraph`. It needs mise, a C compiler, and cargo for the first build, which compiles the tokenizer library. The binary needs cgo and the `sqlite_fts5` build tag; mise sets both. Outside mise, `go test` fails with `no such module: fts5`.

## Tests

`mise run test` runs everything. Tests that need the model are skipped until `docgraph model pull` has run. Nothing is downloaded by the tests.

### Golden files

`testdata/golden` pins chunks, rankings, tool output and vectors for a small wiki in `testdata/fixtures`. After an intended change run `mise run golden` and read the diff: each changed line is a change users will see.

### Measuring retrieval quality

`mise run eval` indexes the `docs/` folder into a temporary project and runs the questions of `eval/docgraph.jsonl`. Run it before and after a change to ranking, parsing or chunking. `DOCGRAPH_BIN=/path/to/docgraph` measures another build.

## Adding a file format

1. If pandoc reads it, add the suffix to `convert.Formats` and register a `Converted` parser in `internal/parse/parse.go`.
2. Otherwise implement the `Parser` interface: it returns sections with their heading path and line range, and knows nothing about tokens.
3. Add the suffix to the default `extensions` in `internal/config`.
4. Add a fixture and refresh the golden files.

## Changing the chunker or the parser

Increase `chunk.Version` whenever the output changes. Existing indexes are processed again on their next sync; without the increase they keep their old chunks until each file is edited.

## Releasing

`mise run dist v1.2.3` builds the archives and `checksums.txt` into `dist/`. macOS is built natively, Linux in Docker containers on an old enough glibc. Upload them to a GitHub release with the same tag: the install script reads them from there.
