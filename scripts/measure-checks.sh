#!/bin/bash
# cspell:ignore trimpath targz ldflags
# Records each check program's size before and after stripping, its archive sizes, and the timing of its run and start-up.
# Usage: scripts/measure-checks.sh [out-dir], with MEASURE_REPO for the repo to judge and MEASURE_RUNS for the suite runs, three by default.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

out="${1:-out/measure}"
case "$out" in /*) ;; *) out="$(pwd)/$out" ;; esac
case "$(pwd)/" in "$out/"*) echo "measure-checks: $out holds this checkout" >&2; exit 1 ;; esac
repo="${MEASURE_REPO:-$(pwd)}"
# MEASURE_BUILD_DIR, out/measure-build by default, keeps the programs, their sizes and first start-up times, so a run measures only changed ones.
built="${MEASURE_BUILD_DIR:-out/measure-build}"
case "$built" in /*) ;; *) built="$(pwd)/$built" ;; esac
rm -rf "$out"
mkdir -p "$out" "$built/stripped" "$built/bundle" "$built/rows"

# ms prints the milliseconds a command takes to run.
# A failing command gets its exit code and last output on stderr.
ms() {
  perl -MTime::HiRes=time -e '$log = "$ENV{MEASURE_TMP}/ms.log"; $t = time(); open($o, ">&", \*STDOUT); open($e, ">&", \*STDERR); open(STDOUT, ">", $log); open(STDERR, ">&", \*STDOUT);
    $st = system(@ARGV); $code = $st == -1 ? 127 : $st & 127 ? 128 + ($st & 127) : $st >> 8; printf $o "%d\n", (time() - $t) * 1000;
    if ($code) { open(L, "<", $log); @l = <L>; @l = @l[-20 .. -1] if @l > 20; print $e "measure-checks: @ARGV exited $code\n", @l }
    exit($code ? 1 : 0)' -- "$@" < /dev/null
}
MEASURE_TMP="$(mktemp -d)"
export MEASURE_TMP
trap 'rm -rf "$MEASURE_TMP"' EXIT

# A program whose check folder is gone leaves no row behind.
for program in "$built"/stripped/fitness-check-* "$built"/rows/fitness-check-*; do
  if [ -e "$program" ] && [ ! -d "cmd/$(basename "$program")" ]; then rm -f "$program"; fi
done
# The old bundle is the engine with every check built in, built beside the stripped checks.
go build -trimpath -buildvcs=false -ldflags="-s -w" -o "$built/bundle/" github.com/may-journal/fitness-runner/go/cmd/fitness &
bundle_build=$!
go build -trimpath -buildvcs=false -ldflags="-s -w" -o "$built/stripped/" ./cmd/...
wait "$bundle_build"
cmp -s "$built/bundle/fitness" "$built/stripped/fitness" || cp "$built/bundle/fitness" "$built/stripped/"

# A row keeps one program's hash, sizes and start-up time, so a program built since its row is measured again.
# cspell:ignore getconf NPROCESSORS ONLN
cores="$(getconf _NPROCESSORS_ONLN)"
changed() { # changed <built> <name> prints the name when the program's row is stale, keeping its new hash beside the row.
  sum="$(shasum -a 256 < "$1/stripped/$2")"
  [ "$(head -n 1 "$1/rows/$2" 2> /dev/null)" = "$sum" ] || { echo "$sum" > "$1/rows/$2.sum" && echo "$2"; }
}
export -f changed
stale="$(for program in "$built"/stripped/fitness-check-*; do basename "$program"; done |
  xargs -P "$cores" -n 1 bash -c "changed \"\$0\" \"\$1\"" "$built" | sort)"

# The checks before were built unstripped, so each changed check is built that way too, for its size.
packages=()
for name in $stale; do packages+=("./cmd/$name"); done
if [ -n "$stale" ]; then
  go build -trimpath -buildvcs=false -o "$MEASURE_TMP/plain/" "${packages[@]}"
fi

# Each program's first start-up is timed one at a time, so no other work slows it. One timer times all, so no timer's start counts.
if [ -n "$stale" ]; then
  # shellcheck disable=SC2086 # Each stale name is one word.
  (cd "$built/stripped" && perl -MTime::HiRes=time -e 'for $p (@ARGV) { $t = time(); open($fh, "-|", "./$p", "--describe") or die "measure-checks: $p: $!\n"; @out = <$fh>;
    close($fh) or do { print STDERR "measure-checks: $p --describe exited ", $? >> 8, "\n", @out; exit 1 };
    open($ms, ">", "../rows/$p.ms"); printf $ms "%d\n", (time() - $t) * 1000; close($ms) }' -- $stale < /dev/null)
fi

# Archiving each program takes most of the time, so one per core runs at once.
archive() { # archive <built> <name> writes the program's row to <built>/rows/<name>.
  work="$(mktemp -d)"
  tar -C "$1/stripped" -cf "$work/$2.tar" "$2"
  gzip -9 -n -k "$work/$2.tar"
  printf '%s\n%s\t%s\t%s\t%s\t%s\n' "$(cat "$1/rows/$2.sum")" "$(wc -c < "$MEASURE_TMP/plain/$2" | tr -d ' ')" "$(wc -c < "$1/stripped/$2" | tr -d ' ')" \
    "$(wc -c < "$work/$2.tar" | tr -d ' ')" "$(wc -c < "$work/$2.tar.gz" | tr -d ' ')" "$(cat "$1/rows/$2.ms")" > "$work/row"
  mv "$work/row" "$1/rows/$2"
  rm -rf "$work" "$1/rows/$2.sum" "$1/rows/$2.ms"
}
export -f archive
printf '%s\n' "$stale" | grep . | xargs -P "$cores" -n 1 bash -c "archive \"\$0\" \"\$1\"" "$built" || [ -z "$stale" ]

printf 'check\tplain_bytes\tstripped_bytes\ttar_bytes\ttargz_bytes\tdescribe_ms\n' > "$out/sizes.tsv"
for program in "$built"/stripped/fitness-check-*; do
  name="$(basename "$program")"
  printf '%s\t%s\n' "${name#fitness-check-}" "$(tail -n 1 "$built/rows/$name")" >> "$out/sizes.tsv"
done

# The suite runs each way, with the bundle alone and with the programs beside the engine, after one run that warms the tools.
# A suite that fails on the repo still has a time worth recording, so a failed run is reported and measured, not fatal.
(cd "$repo" && ms "$built/bundle/fitness" --all > /dev/null) || echo "measure-checks: the warm-up run failed, timing goes on" >&2
printf 'run\tbundle_ms\tprograms_ms\n' > "$out/timing.tsv"
for run in $(seq "${MEASURE_RUNS:-3}"); do
  bundle="$(cd "$repo" && ms "$built/bundle/fitness" --all)" || true
  programs="$(cd "$repo" && ms "$built/stripped/fitness" --all)" || true
  printf '%s\t%s\t%s\n' "$run" "$bundle" "$programs" >> "$out/timing.tsv"
done

awk -F'\t' 'NR > 1 { p += $2; s += $3; t += $4; z += $5; d += $6; if ($6 > m) m = $6 }
  END { printf "checks %d: plain %d KiB, stripped %d KiB, tar %d KiB, tar.gz %d KiB, describe mean %.0f ms, max %d ms\n", NR - 1, p / 1024, s / 1024, t / 1024, z / 1024, d / (NR - 1), m }' "$out/sizes.tsv"
printf 'bundle: %d bytes\n' "$(wc -c < "$built/bundle/fitness" | tr -d ' ')"
awk -F'\t' 'NR > 1 { b += $2; p += $3 } END { printf "suite mean: bundle %.0f ms, programs %.0f ms\n", b / (NR - 1), p / (NR - 1) }' "$out/timing.tsv"
