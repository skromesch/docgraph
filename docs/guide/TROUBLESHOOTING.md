# Troubleshooting

## The MCP server does not start

- **`ENOENT` or "no such file"**: the registered path no longer exists, typically because it contains a version number that an upgrade removed. Register a stable path, such as the link in `/opt/homebrew/bin` or `~/.local/bin`.
- **"no .docgraph/ found here or in any parent"**: the client starts the server in another folder. Add `--project /abs/path` to the command.

## Embedding model mismatch

`index was built with X, config requests Y`: vectors of two models cannot be compared, so the tool refuses to mix them. Restore the old setting, or run `docgraph index --rebuild`.

## ONNX Runtime library not found

Run `docgraph model pull`. If the library is installed elsewhere, set `ONNXRUNTIME_LIB` to the file.

## Index was built from another directory

A project remembers the absolute path of its documentation folder. After moving or renaming the folder, run `docgraph index --rebuild NEW_PATH`.

## A document is missing from the results

1. `docgraph stats --unindexed` tells whether it was left out, and why.
2. `docgraph sync` prints the errors of files that failed.
3. If it is indexed, search for a rare word of it with `-m keyword`. When that works, the question is phrased too differently, or similar pages push it down.

## Results come from outdated or generated pages

Exclude them with `.docgraphignore`, or lower their rank with `search.path_weights`.

## "The file changed since indexing"

The lines on disk are not the ones in the index, so the stored text is shown. The next sync corrects it. If it stays, the server runs with `--no-sync`, or the file fails to process: run `docgraph sync` and read the errors.

## The first tool call is slow

Changed files are processed before the answer. Embedding runs on the CPU, so hundreds of changed sections take minutes. Run `docgraph sync` after a large pull.

## Indexing uses too much memory

Lower `embedding.batch_size`, for example to 8. `--no-embed` avoids the model entirely.
