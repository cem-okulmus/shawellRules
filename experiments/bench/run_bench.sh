#!/bin/bash
#
# Runs each (test-set x scale) combination REPS times against an external
# GraphDB repository via --endpoint/--endpointUpdate . --dataIncluded always DROPs
# and reloads the target graph, so there is no reuse hazard between runs;
# each run is fully self-contained. Parses the --timer phase-breakdown
# table from stdout into experiments/results.csv.
#
# Prerequisites: a running GraphDB instance (default http://localhost:7200,
# override via GRAPHDB_BASE) with a repository named $GRAPHDB_REPO using
# ruleset=empty instead of the default rdfsplus-optimized, so
# GraphDB doesn't materialise extra triples our shapes/rules never wrote.
# ensure_repo() below attempts to create it via the REST API if missing.
set -u
cd "$(dirname "$0")/../.."

GRAPHDB_BASE="${GRAPHDB_BASE:-http://localhost:7200}"
GRAPHDB_REPO="${GRAPHDB_REPO:-shawell-bench}"

ensure_repo() {
  # A bare GET to a SPARQL protocol endpoint (no query= param) returns 400
  # even for a healthy repo, so that's not a valid existence check. Send an
  # actual ASK query -- the same endpoint/method shawellRules will use.
  if curl -sf -G "$GRAPHDB_BASE/repositories/$GRAPHDB_REPO" \
       --data-urlencode "query=ASK{}" \
       -H "Accept: application/sparql-results+json" -o /dev/null; then
    return 0
  fi
  echo "Repository '$GRAPHDB_REPO' not found at $GRAPHDB_BASE -- attempting to create it (ruleset=empty)."
  curl -sf -X PUT "$GRAPHDB_BASE/rest/repositories/$GRAPHDB_REPO" \
    -H "Content-Type: application/json" \
    -d '{
      "id": "'"$GRAPHDB_REPO"'",
      "type": "free",
      "title": "shaWellRules benchmark (no inference)",
      "params": {
        "ruleset": {"name": "ruleset", "label": "Ruleset", "value": "empty"},
        "disable-sameAs": {"name": "disable-sameAs", "label": "Disable owl:sameAs", "value": "true"}
      }
    }' || {
    echo "Automatic repo creation failed -- create it manually in the Workbench (ruleset=empty) and rerun." >&2
    exit 1
  }
}

# label:shapes-basename:extra-flags
#
# Every set except s19 carries stratum annotations and runs as a
# fixpoint/stratified pair, for the evaluation-strategy comparison.
# s19 is unstratifiable by design (well-founded negation cycle) and can
# only run in fixpoint mode.
RUNS=(
  "s15_hot_courses_fixpoint:s15_hot_courses:"
  "s15_hot_courses_stratified:s15_hot_courses:--stratified"
  "s16_lonely_fixpoint:s16_lonely_profs:"
  "s16_lonely_stratified:s16_lonely_profs:--stratified"
  "s17_interest_match_fixpoint:s17_interest_match:"
  "s17_interest_match_stratified:s17_interest_match:--stratified"
  "s18_colleagues_fixpoint:s18_colleagues:"
  "s18_colleagues_stratified:s18_colleagues:--stratified"
  "s19_course_status:s19_course_status:"
  "s20_mentors_fixpoint:s20_mentors:"
  "s20_mentors_stratified:s20_mentors:--stratified"
)
SCALES="1 2 4 8 10 12 14 16 18 20"
REPS=5
TIMEOUT_SECS=90
OUT=experiments/results.csv

echo "test_set,scale_depts,scale_triples,rep,status,total_ms,phase_label,phase_ms" > "$OUT"

ensure_repo
QUERY_EP="$GRAPHDB_BASE/repositories/$GRAPHDB_REPO"
UPDATE_EP="$GRAPHDB_BASE/repositories/$GRAPHDB_REPO/statements"

for run_spec in "${RUNS[@]}"; do
  IFS=':' read -r label ts extra_flags <<< "$run_spec"
  for n in $SCALES; do
    combined="experiments/combined/${ts}__d${n}.ttl"
    ruleset="experiments/shapes/${ts}.lp"
    triples=$(($(wc -l < "experiments/data/scaled/lubm_d${n}.nt")))

    for rep in $(seq 1 $REPS); do
      out=$(timeout $TIMEOUT_SECS ./shawellRules \
            --endpoint "$QUERY_EP" --endpointUpdate "$UPDATE_EP" \
            --shaclDoc "$combined" --ruleSet "$ruleset" \
            --dataIncluded --timer --omitVR $extra_flags 2>&1)
      rc=$?

      # rc=0 (conforms) and rc=1 (validated, found violations) are both
      # legitimate outcomes; only rc=124 (timeout) or rc>=2 (real errors,
      # e.g. CLI/parse failures) are failures.
      if [ $rc -eq 124 ]; then
        echo "$label,$n,$triples,$rep,timeout,,," >> "$OUT"
        echo "TIMEOUT: $label d$n rep$rep"
        continue
      fi
      if [ $rc -ge 2 ]; then
        echo "$label,$n,$triples,$rep,error,,," >> "$OUT"
        echo "ERROR: $label d$n rep$rep (rc=$rc)"
        continue
      fi

      total_ms=$(echo "$out" | grep -E "^Total\s" | grep -oE "[0-9]+\.[0-9]+" | head -1)
      if [ -z "$total_ms" ]; then
        echo "$label,$n,$triples,$rep,no_timer_output,,," >> "$OUT"
        echo "NO TIMER OUTPUT: $label d$n rep$rep"
        continue
      fi

      echo "$out" | grep -E "^[A-Za-z].*:\s*[0-9]+\.[0-9]+ ms$" | while IFS= read -r line; do
        phase_label=$(echo "$line" | sed -E 's/\s*:\s*[0-9.]+ ms$//' | sed -E 's/[[:space:]]+$//')
        ms=$(echo "$line" | grep -oE "[0-9]+\.[0-9]+")
        echo "$label,$n,$triples,$rep,ok,$total_ms,\"$phase_label\",$ms" >> "$OUT"
      done

      echo "ok: $label d$n rep$rep total=${total_ms}ms"
    done
  done
done

echo "DONE. Results in $OUT"
