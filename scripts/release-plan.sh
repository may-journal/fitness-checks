#!/bin/sh
# Prints as a JSON array each next tag, fitness-check-<name>-vX.Y.Z, for the
# checks HEAD alters since their last tag, or 1.0.0 for an untagged check.
set -eu
here="$(cd "$(dirname "$0")" && pwd)"
cd "$(git rev-parse --show-toplevel)"

# bump prints 3, 2, 1 or 0 for a major, minor, patch or no release. A "!" or a
# BREAKING CHANGE footer is major, feat minor, and fix, perf, revert or (deps) patch.
bump() {
  message="$(git log -1 --format=%B "$1")"
  subject="$(printf '%s\n' "$message" | head -n 1)"
  if printf '%s\n' "$subject" | grep -qE '^[a-z]+(\([^)]*\))?!:' ||
    printf '%s\n' "$message" | grep -qE '^BREAKING[ -]CHANGE:'; then
    echo 3
  elif printf '%s\n' "$subject" | grep -qE '^feat(\([^)]*\))?:'; then
    echo 2
  elif printf '%s\n' "$subject" | grep -qE '^((fix|perf|revert)(\([^)]*\))?|[a-z]+\(deps\)):|^Revert "'; then
    echo 1
  else
    echo 0
  fi
}

# Each distinct tagged commit's changed-checks.sh --each lines, and each
# commit's bump, are worked out once each.
cache="$(mktemp -d)"
trap 'rm -rf "$cache"' EXIT
# cspell:ignore objectname
# Each check with its newest tag fitness-check-<check>-vX.Y.Z and the commit
# it marks, or none. One read of the tags lists them newest first.
latest="$(git for-each-ref --sort=-v:refname --format='%(refname) %(*objectname) %(objectname)' 'refs/tags/fitness-check-*' |
  awk -v checks="$(ls -d cmd/fitness-check-* | sed 's|^cmd/fitness-check-||' | tr '\n' ' ')" '
    BEGIN { n = split(checks, names, " ") }
    {
      for (i = 1; i <= n; i++) {
        if (!(names[i] in found) && $1 ~ ("^refs/tags/fitness-check-" names[i] "-v[0-9].*[.][0-9].*[.][0-9]")) found[names[i]] = substr($1, 11) " " $2
      }
    }
    END { for (i = 1; i <= n; i++) print names[i], (names[i] in found ? found[names[i]] : "") }')"
tags=""
while read -r check last base; do
  if [ -z "$last" ]; then
    tags="$tags fitness-check-$check-v1.0.0"
    continue
  fi
  [ -f "$cache/$base" ] || "$here/changed-checks.sh" --each "$base" < /dev/null > "$cache/$base"
  level=0
  # The commits that can alter the check, as check-commits.sh finds them.
  for commit in $(awk -v c="\"$check\"" 'index($0, c) { print $1 }' "$cache/$base"); do
    [ -f "$cache/bump-$commit" ] || bump "$commit" > "$cache/bump-$commit"
    read -r this < "$cache/bump-$commit"
    [ "$this" -gt "$level" ] && level="$this"
  done
  version="${last##*-v}"
  major="${version%%.*}"
  rest="${version#*.}"
  minor="${rest%%.*}"
  patch="${rest#*.}"
  case "$level" in
  3) next="$((major + 1)).0.0" ;;
  2) next="$major.$((minor + 1)).0" ;;
  1) next="$major.$minor.$((patch + 1))" ;;
  *) continue ;;
  esac
  tags="$tags fitness-check-$check-v$next"
done <<EOF
$latest
EOF

"$here/json-array.sh" $tags
