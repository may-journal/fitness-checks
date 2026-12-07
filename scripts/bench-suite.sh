#!/bin/bash
# Times the full suite on two checkouts, each with its own checks, ten turns each by default, and prints the medians.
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
for s in base new; do
  wall="$(jq -r --arg s "$s" '.results[] | select(.name == $s) | .measurements[0].time_wall_clock.value * 1000 | floor' "$out"/hyperfine-*.json | median)"
  total="$(grep -ho '· [0-9]*ms$' "$out/$s"/run-*.txt | tr -dc '0-9\n' | median)"
  printf '%s\twall %s ms\trunner total %s ms\n' "$s" "$wall" "$total"
done
printf 'load\t%s to %s\n' "$(awk '{ print $1 }' "$out/load.txt" | sort -n | head -n 1)" "$(awk '{ print $1 }' "$out/load.txt" | sort -n | tail -n 1)"
printf 'check\tbase ms\tnew ms\n'
for s in base new; do
  jq -s -r '[.[].checks[]] | group_by(.name)[] | (map(.ms) | sort) as $a | [.[0].name, ($a | if length % 2 == 1 then .[length / 2 | floor] else (.[length / 2 - 1] + .[length / 2]) / 2 end)] | @tsv' "$out/$s"/run-*.json | sort > "$out/$s.tsv"
done
join -t "$(printf '\t')" "$out/base.tsv" "$out/new.tsv" | sort -t "$(printf '\t')" -k2,2nr
