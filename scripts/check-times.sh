#!/bin/bash
# cspell:ignore trimpath ldflags buildvcs
# Prints each check's fastest time over a few suite runs on one repo, and leaves the last report without its times in <out-dir>/report.txt.
# Usage: scripts/check-times.sh [out-dir], with MEASURE_REPO for the repo to judge and MEASURE_RUNS for the suite runs, three by default.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

out="${1:-out/check-times}"
case "$out" in /*) ;; *) out="$(pwd)/$out" ;; esac
repo="${MEASURE_REPO:-$(pwd)}"
mkdir -p "$out/bin"
go build -trimpath -buildvcs=false -ldflags="-s -w" -o "$out/bin/" github.com/may-journal/fitness-runner/go/cmd/fitness ./cmd/...

# A suite that fails on the repo still has times worth reading, so a failed run goes on.
for run in $(seq "${MEASURE_RUNS:-3}"); do
  (cd "$repo" && NO_COLOR=1 "$out/bin/fitness" --all --json="$out/run-$run.json" > "$out/raw.txt" 2>&1) || true
done
# The summary lines and the table's last column carry the run's times, so the report drops them.
grep -Ev '^(Slowest:|[^ ]+ [0-9]+ of [0-9]+ checks passed)' "$out/raw.txt" | sed -E '/^│/s/│[^│]*│$/│/' > "$out/report.txt" || true
rm -f "$out/raw.txt"

printf 'check\tmin_ms\tfiles\n'
jq -rs '[.[].checks[]] | group_by(.name)[] | [.[0].name, (map(.ms) | min), .[0].filesChecked] | @tsv' "$out"/run-*.json | sort -t "$(printf '\t')" -k2,2nr
