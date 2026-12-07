#!/bin/bash
# Times two checkouts' own checks, the full suite and then each check alone, and prints median wall and processor times.

# Usage: scripts/bench-suite.sh <base checkout> <new checkout> [runs] [out-dir]

# The sides swap who goes first, and no run reuses another: FITNESS_NO_CACHE is set and GOFLAGS holds -count=1.
# cspell:ignore hyperfine
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

base="$(cd "$1" && pwd)"
new="$(cd "$2" && pwd)"
runs="${3:-10}"
out="${4:-out/bench-suite}"
mkdir -p "$out"
out="$(cd "$out" && pwd)"
rm -rf "$out/base" "$out/new"
(cd "$base" && go build -o "$out/base/bin/" ./cmd/...)
(cd "$new" && go build -o "$out/new/bin/" ./cmd/...)
bundle="$("${FITNESS_INSTALL_DIR:-$HOME/.local/share/fitness}/fitness-install" --version latest --install-only | tail -n 1)"
cache="${FITNESS_CACHE_DIR:-${XDG_CACHE_HOME:-$HOME/.cache}/fitness}"

# side prints the command that runs the suite once on one side, keeping run i's report and output.
side() {
  printf 'cd %q && env NO_COLOR=1 FITNESS_NO_CACHE=1 GOFLAGS=-count=1 FITNESS_CHECKS_DIR=%q %q --all --json=%q > %q 2>&1' \
    "$3" "$out/$1/bin" "$bundle/fitness" "$out/$1/run-$2.json" "$out/$1/run-$2.txt"
}

# alone prints the command that runs one check, $2, on one side.
alone() {
  printf 'cd %q && env NO_COLOR=1 FITNESS_NO_CACHE=1 GOFLAGS=-count=1 FITNESS_CHECKS_DIR=%q %q %q > /dev/null 2>&1' \
    "$(dir "$1")" "$out/$1/bin" "$bundle/fitness" "$2"
}

# dir prints the checkout of one side.
dir() { if [ "$1" = base ]; then echo "$base"; else echo "$new"; fi; }

for i in $(seq "$runs"); do
  first=base second=new
  [ $((i % 2)) = 0 ] && first=new second=base
  # Checks released before 2026.12.07 keep verified workflow calls there, which would spare one side its GitHub reads.
  hyperfine --shell=bash --ignore-failure --runs 1 --prepare "rm -rf '$cache/workflow-ref-exists'" \
    -n "$first" "$(side "$first" "$i" "$(dir "$first")")" -n "$second" "$(side "$second" "$i" "$(dir "$second")")" \
    --export-json "$out/hyperfine-$i.json" > /dev/null
  uptime | sed 's/.*load averages*: //' >> "$out/load.txt"
done

median() { sort -n | awk '{ v[NR] = $1 } END { if (NR % 2) print v[(NR + 1) / 2]; else print (v[NR / 2] + v[NR / 2 + 1]) / 2 }'; }
# ms prints, for side $1, the wall or cpu time ($2) of each run in the hyperfine files after them, in whole milliseconds.
ms() {
  side="$1" field="$2"
  shift 2
  jq -r --arg s "$side" --arg f "$field" '.results[] | select(.name == $s) | .measurements[0] | if $f == "cpu" then .time_user.value + .time_system.value else .time_wall_clock.value end | . * 1000 | floor' "$@"
}
for s in base new; do
  wall="$(ms "$s" wall "$out"/hyperfine-*.json | median)"
  cpu="$(ms "$s" cpu "$out"/hyperfine-*.json | median)"
  total="$(grep -ho '· [0-9]*ms$' "$out/$s"/run-*.txt | tr -dc '0-9\n' | median)"
  printf '%s\twall %s ms\tprocessor %s ms\trunner total %s ms\n' "$s" "$wall" "$cpu" "$total"
done
printf 'load\t%s to %s\n' "$(awk '{ print $1 }' "$out/load.txt" | sort -n | head -n 1)" "$(awk '{ print $1 }' "$out/load.txt" | sort -n | tail -n 1)"
printf 'check\tbase ms\tnew ms\n'
for s in base new; do
  jq -s -r '[.[].checks[]] | group_by(.name)[] | (map(.ms) | sort) as $a | [.[0].name, ($a | if length % 2 == 1 then .[length / 2 | floor] else (.[length / 2 - 1] + .[length / 2]) / 2 end)] | @tsv' "$out/$s"/run-*.json | sort > "$out/$s.tsv"
done
join -t "$(printf '\t')" "$out/base.tsv" "$out/new.tsv" | sort -t "$(printf '\t')" -k2,2nr

# Each check alone, the sides again taking turns, so a check's processor time is its own.
mkdir -p "$out/alone"
checks="$(cut -f 1 "$out/base.tsv")"
for i in $(seq "$runs"); do
  first=base second=new
  [ $((i % 2)) = 0 ] && first=new second=base
  for check in $checks; do
    hyperfine --shell=bash --ignore-failure --runs 1 --prepare "rm -rf '$cache/workflow-ref-exists'" \
      -n "$first" "$(alone "$first" "$check")" -n "$second" "$(alone "$second" "$check")" \
      --export-json "$out/alone/$check.$i.json" > /dev/null
  done
done
printf 'check alone\tbase processor ms\tnew processor ms\tbase wall ms\tnew wall ms\n'
for check in $checks; do
  printf '%s\t%s\t%s\t%s\t%s\n' "$check" \
    "$(ms base cpu "$out/alone/$check".*.json | median)" "$(ms new cpu "$out/alone/$check".*.json | median)" \
    "$(ms base wall "$out/alone/$check".*.json | median)" "$(ms new wall "$out/alone/$check".*.json | median)"
done | sort -t "$(printf '\t')" -k2,2nr
