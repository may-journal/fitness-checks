#!/bin/sh
# Picks one share of the requirement suite so CI runs it as parallel jobs.
# Usage: scripts/requirement-shard.sh <i>/<n>, checks [JSON array of check names [<i>/<n>]], shares [JSON array], budget [JSON array], or suite [base].
set -eu

# suite prints true when a change since base touches the shared suite or the
# slow release scripts. It also does with no base.
if [ "${1:-}" = suite ]; then
  base="${2:-}"
  if [ -z "$base" ] || ! git cat-file -e "$base^{commit}" 2>/dev/null; then
    echo true
  elif git diff --name-only "$base" HEAD |
    grep -qE '^(go\.(mod|sum)|tests/|\.github/workflows/checks\.yml|scripts/(release-bundle-build|requirement-shard)\.sh)'; then
    echo true
  else
    echo false
  fi
  exit 0
fi
cd "$(dirname "$0")/.."

# folders prints the requirement folders the named checks own, or every
# check's folders when no array is given. A check may split its folder into
# subfolders, each a package of its own, so a slow folder runs in two shares.
folders() {
  names="$(printf '%s' "${1:-}" | tr -d '[]"' | tr ',' ' ')"
  [ -n "${1:-}" ] || names="$(ls -d cmd/fitness-check-* | sed 's|^cmd/fitness-check-||')"
  # One grep names the first name that is no check name.
  # shellcheck disable=SC2086
  bad="$(printf '%s\n' $names | grep -vxE '[a-z0-9-]+' | head -n 1)"
  if [ -n "$names" ] && [ -n "$bad" ]; then
    echo "requirement-shard.sh: $bad is not a check name" >&2
    exit 1
  fi
  for name in $names; do
    if [ -d "cmd/fitness-check-$name/requirements" ]; then
      find "cmd/fitness-check-$name/requirements" -type d | sort | sed 's|^|./|'
    fi
  done
}

# deal prints, for the folders of the named checks (every check with no array),
# a line of share, CI seconds and folder per folder. Each folder weighs the
# seconds tests/requirement-folder-times.tsv gives it, or their mean when it has
# no row. The slowest folder goes first to the lightest share. With no share
# count it deals as many shares as the folders' seconds hold their slowest
# folder, or a minute when that is faster, so the job count stays bounded.
deal() {
  all="$(folders "${1:-}")" || exit 1
  [ -n "$all" ] || return 0
  times=tests/requirement-folder-times.tsv
  [ -f "$times" ] || { echo "requirement-shard.sh: $times is missing" >&2; exit 1; }
  weighed="$(printf '%s\n' "$all" | awk -F'\t' '
    FNR == NR { if ($0 !~ /^#/) { weight[$1] = $2; sum += $2; rows++ }; next }
    { name = $0; sub(/^\.\/cmd\/fitness-check-/, "", name); sub(/\/requirements$/, "", name); sub(/\/requirements\//, "/", name)
      w = (name in weight) ? weight[name] : (rows ? sum / rows : 1); printf "%012.3f\t%s\n", w, $0 }
  ' "$times" - | sort -t"$(printf '\t')" -k1,1r -k2,2)"
  n="${2:-$(printf '%s\n' "$weighed" | awk -F'\t' '
    { sum += $1; if ($1 > slowest) slowest = $1 }
    END { if (slowest < 60) slowest = 60; n = int(sum / slowest); if (n * slowest < sum) n++; print (n < 1 ? 1 : n) }')}"
  printf '%s\n' "$weighed" | awk -v n="$n" -F'\t' '
    {
      lightest = 1
      for (s = 2; s <= n; s++) if (load[s] < load[lightest]) lightest = s
      load[lightest] += $1
      printf "%d/%d\t%s\t%s\n", lightest, n, $1, $2
    }'
}

# shares prints, as a JSON array of <i>/<n>, the shares deal makes of the named
# checks' folders. It prints [] for none.
if [ "${1:-}" = shares ]; then
  dealt="$(deal "${2:-}")" || exit 1
  # shellcheck disable=SC2046
  scripts/json-array.sh $(printf '%s\n' "$dealt" | awk -F'\t' 'NF { split($1, s, "/"); n = s[2] }
    END { for (i = 1; i <= n; i++) print i "/" n }')
  exit 0
fi

# budget prints the whole minutes a share's step may take: the largest share's
# CI seconds plus 25%, rounded up. It is at least the two minutes the step
# always had, since the step also builds the programs before it tests.
if [ "${1:-}" = budget ]; then
  dealt="$(deal "${2:-}")" || exit 1
  printf '%s\n' "$dealt" | awk -F'\t' 'NF { load[$1] += $2 }
    END { for (s in load) if (load[s] > largest) largest = load[s]
      m = int(largest * 1.25 / 60); if (m * 60 < largest * 1.25) m++; print (m < 2 ? 2 : m) }'
  exit 0
fi

# checks prints the folders of the named checks, or only share <i>/<n> of them.
if [ "${1:-}" = checks ]; then
  if [ -z "${3:-}" ]; then
    folders "${2:-}"
    exit 0
  fi
  i="${3%/*}"
  n="${3#*/}"
  [ "$3" = "$i/$n" ] || { echo "requirement-shard.sh: $3 is not <i>/<n>" >&2; exit 1; }
  case "$3" in
  */*/* | */ | /* | *[!0-9/]*) echo "requirement-shard.sh: $3 is not <i>/<n>" >&2; exit 1 ;;
  esac
  [ "$i" -ge 1 ] && [ "$i" -le "$n" ] || {
    echo "requirement-shard.sh: share $i is not between 1 and $n" >&2
    exit 1
  }
  dealt="$(deal "${2:-}" "$n")" || exit 1
  printf '%s\n' "$dealt" | awk -v share="$3" -F'\t' '$1 == share { print $3 }'
  exit 0
fi

# <i>/<n> prints the -run pattern for share i of n of the root requirements package.
share="${1:?usage: scripts/requirement-shard.sh <i>/<n> or checks <JSON array>}"
case "$share" in */*/* | */ | /*) echo "requirement-shard.sh: $share is not <i>/<n>" >&2; exit 1 ;; */*) ;; *) echo "requirement-shard.sh: $share is not <i>/<n>" >&2; exit 1 ;; esac
i="${share%/*}"
n="${share#*/}"
case "$i/$n" in
*[!0-9/]* | /* | */) echo "requirement-shard.sh: $share is not <i>/<n>" >&2; exit 1 ;;
esac
[ "$i" -ge 1 ] && [ "$i" -le "$n" ] || {
  echo "requirement-shard.sh: share $i is not between 1 and $n" >&2
  exit 1
}

# The test names come from the source, so no test binary is built to pick.
[ -f tests/requirement-times.tsv ] || { echo "requirement-shard.sh: tests/requirement-times.tsv is missing" >&2; exit 1; }
names="$(grep -ho '^func Test[A-Za-z0-9_]*' requirements/*_test.go | sed 's/^func //' | grep -vx TestMain | sort)"
# Each test weighs the seconds tests/requirement-times.tsv gives it, or their
# mean when it has no row. The heaviest goes first to the lightest share.
printf '%s\n' "$names" | awk -F'\t' '
  FNR == NR { if ($0 !~ /^#/) { weight[$1] = $2; sum += $2; rows++ }; next }
  { w = ($1 in weight) ? weight[$1] : (rows ? sum / rows : 1); printf "%012.3f\t%s\n", w, $1 }
' tests/requirement-times.tsv - | sort -t"$(printf '\t')" -k1,1r -k2,2 | awk -v i="$i" -v n="$n" -F'\t' '
  {
    lightest = 1
    for (s = 2; s <= n; s++) if (load[s] < load[lightest]) lightest = s
    load[lightest] += $1
    if (lightest == i) { picked = picked sep $2; sep = "|" }
  }
  END {
    if (picked == "") { print "requirement-shard.sh: share " i " of " n " holds no test" > "/dev/stderr"; exit 1 }
    printf "^(%s)$\n", picked
  }'
