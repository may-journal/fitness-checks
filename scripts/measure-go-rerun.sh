#!/bin/sh
# cspell:ignore gsub hardlinks Sgzr
# Times go-test and go-vet on a copy of each repo: unchanged, after a Go test file changed and after go.sum alone changed.
# Usage: scripts/measure-go-rerun.sh <fitness> <checks-dir> <repo>..., printing each repo, case, check, median and least ms of MEASURE_RUNS runs, pass and count.
set -eu

fitness="${1:?usage: scripts/measure-go-rerun.sh <fitness> <checks-dir> <repo>...}"
checks="$(cd "${2:?usage: scripts/measure-go-rerun.sh <fitness> <checks-dir> <repo>...}" && pwd)"
shift 2
runs="${MEASURE_RUNS:-5}"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

# run judges the repo copy once and appends each check's name, ms, pass and count to $work/case.tsv.
# CI is unset, since a CI run never skips, and the remembered passes go to a cache of this script's own.
run() {
  (cd "$copy" && env -u CI FITNESS_CACHE_DIR="$work/cache" FITNESS_CHECKS_DIR="$checks" \
    "$fitness" --policy=external --checks=go-test,go-vet --all --json="$work/report.json" > "$work/run.log" 2>&1) || true
  awk -F'[:,]' '/"name"/ { gsub(/[ "]/, "", $2); name = $2 } /"ok"/ { gsub(/ /, "", $2); ok = $2 }
    /"ms"/ { gsub(/ /, "", $2); ms = $2 } /"filesChecked"/ { gsub(/ /, "", $2); print name "\t" ms "\t" ok "\t" $2 }' \
    "$work/report.json" >> "$work/case.tsv"
}

# report prints the median and least time of each check over the runs in $work/case.tsv, then empties it.
report() {
  for check in go-test go-vet; do
    awk -F'\t' -v c="$check" '$1 == c' "$work/case.tsv" | sort -t"$(printf '\t')" -k2,2n |
      awk -F'\t' -v repo="$name" -v kind="$1" '{ ms[NR] = $2; ok = $3; n = $4 }
        END { if (NR) printf "%s\t%s\t%s\t%d\t%d\t%s\t%s\n", repo, kind, $1, ms[int((NR + 1) / 2)], ms[1], ok, n }'
  done
  : > "$work/case.tsv"
}

for repo in "$@"; do
  name="$(basename "$repo")"
  copy="$work/$name"
  git clone -q --no-hardlinks "$repo" "$copy"
  : > "$work/case.tsv"

  # One run warms go's own caches for the copy's path and is not timed.
  run
  : > "$work/case.tsv"
  for _ in $(seq "$runs"); do run; done
  report unchanged

  # Each run follows a new comment line in the first tracked Go test file, in a repo that has one.
  file="$(git -C "$copy" ls-files '*_test.go' | grep -vE '(^|/)(testdata|vendor)/' | head -1)"
  if [ -n "$file" ]; then
    for i in $(seq "$runs"); do
      printf '\n// measure %s\n' "$i" >> "$copy/$file"
      run
    done
    report go-file
  fi

  # Each run follows a new go.sum line for a module nothing imports.
  sum="$(dirname "$(git -C "$copy" ls-files 'go.mod' '*/go.mod' | grep -vE '(^|/)(testdata|vendor)/' | head -1)")/go.sum"
  for i in $(seq "$runs"); do
    printf 'example.com/measure%s v1.0.0 h1:NIvaJDMOsjHA8n1jAhLSgzrAzy1Hgr+hNrb57e+94F0=\n' "$i" >> "$copy/$sum"
    run
  done
  report go-sum
done
