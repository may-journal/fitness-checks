#!/bin/sh
# Writes the CI seconds scripts/requirement-shard.sh balances by, per root test
# and per check folder, to tests/requirement-times.tsv and requirement-folder-times.tsv.
# Usage: scripts/requirement-times.sh <log>..., each one requirement job's output.
set -eu
cd "$(dirname "$0")/.."
[ "$#" -gt 0 ] || { echo "usage: scripts/requirement-times.sh <go test log>..." >&2; exit 1; }

# Each log is read once, so a pipe such as <(gh run view --log) works too.
logs="$(cat "$@")"
# A parallel test reports no time of its own, so its cases one level down,
# such as Test0001_2/its_case, add up to its time. A CI log line opens with a timestamp.
times="$(sed -nE 's/^(.*Z )?    --- (PASS|FAIL): (Test[A-Za-z0-9_]+)\/[^ ]+ \(([0-9.]+)s\)$/\3	\4/p' <<LOGS
$logs
LOGS
)"
# A check's folder takes the seconds its package's ok line reports, and a
# subfolder is a row of its own, such as requirements/docs. Rows the logs
# leave out keep their old seconds, so a partial run drops no folder.
folders="$(sed -nE 's/^(.*Z )?ok[[:space:]]+github\.com\/may-journal\/fitness-checks\/cmd\/fitness-check-([a-z0-9-]+)\/requirements(\/[a-z0-9\/-]+)?[[:space:]]+([0-9.]+)s$/\2\3	\4/p' <<LOGS
$logs
LOGS
)"
[ -n "$times$folders" ] || { echo "requirement-times.sh: the logs hold no case or folder times" >&2; exit 1; }
if [ -n "$times" ]; then
  {
    echo "# Seconds the cases of each root requirement test took together in CI; scripts/requirement-times.sh writes it."
    printf '%s\n' "$times" | awk -F'\t' '{ sum[$1] += $2 } END { for (t in sum) printf "%s\t%d\n", t, sum[t] + 0.5 }' | sort
  } > tests/requirement-times.tsv
  echo "requirement-times.sh: wrote $(grep -vc '^#' tests/requirement-times.tsv) test times to tests/requirement-times.tsv"
fi
if [ -n "$folders" ]; then
  old="$(grep -v '^#' tests/requirement-folder-times.tsv 2> /dev/null || true)"
  new="$(printf '%s\n' "$folders" | awk -F'\t' '$2 > t[$1] { t[$1] = $2 } END { for (c in t) printf "%s\t%d\n", c, t[c] + 0.5 }')"
  {
    echo "# Seconds each check's requirement folder took in CI; scripts/requirement-times.sh writes it."
    printf '%s\n%s\n' "$new" "$old" | awk -F'\t' 'NF == 2 && !seen[$1]++' | sort
  } > tests/requirement-folder-times.tsv
  echo "requirement-times.sh: wrote $(grep -vc '^#' tests/requirement-folder-times.tsv) folder times to tests/requirement-folder-times.tsv"
fi
