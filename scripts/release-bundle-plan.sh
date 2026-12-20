#!/bin/sh
# Prints the next bundle tag, fitness-bundle-vX.Y.Z, when HEAD's check versions differ from the newest bundle's, or nothing.
# It bumps by the largest check change: a removed check is major, and an added check minor.
set -eu
here="$(cd "$(dirname "$0")" && pwd)"
cd "$(git rev-parse --show-toplevel)"

prefix="fitness-bundle-v"
now="$("$here/release-bundle-checks.sh" HEAD)"
last="$(git tag -l "$prefix[0-9]*.[0-9]*.[0-9]*" --sort=-v:refname | head -n 1)"
if [ -z "$last" ]; then
  echo "${prefix}1.0.0"
  exit 0
fi
then="$("$here/release-bundle-checks.sh" "$last")"

# level prints 3, 2, 1 or 0 for the largest change from the "then" lines to the "now" lines.
level="$(printf '%s\n--\n%s\n' "$then" "$now" | awk '
  $0 == "--" { after = 1; next }
  !after { old[$1] = $2; next }
  { seen[$1] = 1
    if (!($1 in old)) { up(2); next }
    split(old[$1], a, "."); split($2, b, ".")
    if (b[1] != a[1]) up(3); else if (b[2] != a[2]) up(2); else if (b[3] != a[3]) up(1) }
  function up(n) { if (n > max) max = n }
  END { for (c in old) if (!(c in seen)) up(3); print max + 0 }')"

version="${last#"$prefix"}"
major="${version%%.*}"
rest="${version#*.}"
minor="${rest%%.*}"
patch="${rest#*.}"
case "$level" in
3) echo "$prefix$((major + 1)).0.0" ;;
2) echo "$prefix$major.$((minor + 1)).0" ;;
1) echo "$prefix$major.$minor.$((patch + 1))" ;;
esac
