#!/bin/sh
# Measure retrieval quality on this repository's own documentation: index docs/
# into a temporary project and run eval/docgraph.jsonl.
#
#   scripts/eval.sh                                   # bin/docgraph, all modes
#   scripts/eval.sh --modes hybrid --failures hybrid  # extra flags go to `docgraph eval`
#   DOCGRAPH_BIN=/path/to/docgraph scripts/eval.sh    # measure another build
#   DATASET=my.jsonl scripts/eval.sh
#
# Needs the model (`docgraph model pull`), except with --modes keyword.
set -eu
root="$(cd "$(dirname "$0")/.." && pwd)"
bin="${DOCGRAPH_BIN:-$root/bin/docgraph}"
dataset="${DATASET:-$root/eval/docgraph.jsonl}"
case "$dataset" in /*) ;; *) dataset="$PWD/$dataset" ;; esac
case "$bin" in /*) ;; *) bin="$PWD/$bin" ;; esac

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT INT TERM
# only files git knows or would add: ignored local notes must not change the result
(cd "$root" && git ls-files -co --exclude-standard -z docs | xargs -0 tar -cf -) | tar -xf - -C "$tmp"
cd "$tmp"
"$bin" init >/dev/null
case " $* " in
  *" --modes keyword "*|*" --modes=keyword "*) "$bin" index --no-embed docs >/dev/null 2>"$tmp/log" || { cat "$tmp/log" >&2; exit 1; } ;;
  *) "$bin" index docs >/dev/null 2>"$tmp/log" || { cat "$tmp/log" >&2; exit 1; } ;;
esac
"$bin" eval "$dataset" "$@"
