#!/bin/bash
# Generate combined data+shapes files for the benchmark harness.
#
# A combined file is simply the scaled N-Triples data with the shapes
# Turtle document appended (Turtle is a superset of N-Triples, so the
# concatenation is a valid Turtle document).
#
# Usage:
#   gen_combined.sh [set ...]          -- all scales for the given sets
#   SCALES="1 2 4" gen_combined.sh s5_coauthors
#
# With no arguments, regenerates every set found in experiments/shapes.
# Set SCALES to restrict which data scales are combined (default: every
# lubm_d*.nt present in experiments/data/scaled).
set -eu
cd "$(dirname "$0")/../.."

SHAPES_DIR=experiments/shapes
DATA_DIR=experiments/data/scaled
OUT_DIR=experiments/combined

if [ $# -gt 0 ]; then
  SETS="$*"
else
  SETS=$(ls "$SHAPES_DIR"/*.ttl | xargs -n1 basename | sed 's/\.ttl$//')
fi

if [ -z "${SCALES:-}" ]; then
  SCALES=$(ls "$DATA_DIR"/lubm_d*.nt | sed 's/.*lubm_d//;s/\.nt//' | sort -n)
fi

mkdir -p "$OUT_DIR"

for ts in $SETS; do
  shapes="$SHAPES_DIR/$ts.ttl"
  if [ ! -f "$shapes" ]; then
    echo "skip: no shapes file $shapes" >&2
    continue
  fi
  for n in $SCALES; do
    data="$DATA_DIR/lubm_d$n.nt"
    if [ ! -f "$data" ]; then
      echo "skip: no data file $data" >&2
      continue
    fi
    out="$OUT_DIR/${ts}__d${n}.ttl"
    cat "$data" "$shapes" > "$out"
    echo "wrote $out"
  done
done
