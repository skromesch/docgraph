# Ignore rules

Which files are left out is decided in this order:

1. `index.exclude_dirs`: folders with these names are never entered.
2. `index.ignore` in the config file, then `.docgraphignore` in the root of the indexed folder. Both use `.gitignore` syntax and form one list; the last matching line wins.
3. `index.extensions`: what is left has to have a known type.

## Pattern examples

| Pattern | Matches |
|---|---|
| `Archive/` | every folder named Archive, with its contents |
| `/Draft.md` | the file in the root only |
| `*.txt` | text files at any depth |
| `**/GeneratedDocs/` | generated folders at any depth |
| `!Important.txt` | takes the file back into the index |

## Taking back an excluded file

A `!` line works for files that an earlier pattern excluded, including the defaults: `!CLAUDE.md` in `.docgraphignore` makes those files searchable. It does not work below an excluded folder, because the folder is not entered at all. Exclude `Archive/*` in place of `Archive/`, and then `!Archive/keep.md` has an effect.

## What happens to indexed documents

A document that becomes ignored is removed from the index by the next sync. Deleting the rule brings it back, but its vectors are computed again, because unused cache entries are dropped after each run.

A folder that cannot be read because of its permissions is a different case: its documents stay in the index, and the run reports an error.

## Generated API pages

Large generated reference pages are the most common reason for poor results: they contain every term many times. Exclude them, or lower them with `search.path_weights` when they have to stay searchable.
