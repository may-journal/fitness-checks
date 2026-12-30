#!/bin/sh
# Proves a built bundle on this platform runs every check it holds, each describing itself like its own program at HEAD.
# Usage: scripts/release-bundle-smoke.sh <tag> <out-dir>, after release-bundle-build.sh.
# cspell:ignore trimpath buildvcs ldflags
set -eu

tag="${1:?usage: scripts/release-bundle-smoke.sh <tag> <out-dir>}"
out="$(cd "${2:?usage: scripts/release-bundle-smoke.sh <tag> <out-dir>}" && pwd)"
cd "$(git rev-parse --show-toplevel)"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
mkdir -p "$work/unpacked" "$work/own" "$work/repo"
tar -xf "$out/$tag-$(go env GOOS)-$(go env GOARCH).tar" -C "$work/unpacked"
program="$work/unpacked/fitness-bundle"
[ -x "$program" ] || { echo "release-bundle-smoke: $tag holds no fitness-bundle program" >&2; exit 1; }
# Each check runs on an empty repo, where it judges nothing and must still answer, even that it could not judge.
git -C "$work/repo" init -q
git -C "$work/repo" -c user.name=t -c user.email=t@t commit -q --allow-empty -m empty

jq -r '.checks | keys[]' "$out/$tag.checks.json" > "$work/checks"
# One go build makes every check's own program, plus the one that judges a describe line as the engine would.
sed 's|^|./cmd/fitness-check-|' "$work/checks" |
  xargs go build -trimpath -buildvcs=false -ldflags="-s -w" -o "$work/own/" ./scripts/describe-patterns

failed=0
while read -r check; do
  want="$("$work/own/fitness-check-$check" --describe < /dev/null | jq -cS .)"
  if line="$("$program" check "$check" --describe < /dev/null)"; then
    got="$(printf '%s\n' "$line" | jq -cS .)" || got="an unreadable line"
  else
    got="no describe line"
  fi
  if [ "$got" != "$want" ]; then
    echo "release-bundle-smoke: $check describes $got in the bundle, but $want on its own" >&2
    failed=1
  fi
  printf '%s\n' "$want" | "$work/own/describe-patterns" "$check" || failed=1
  code=0
  "$program" check "$check" --root "$work/repo" > "$work/result.json" 2> "$work/stderr" < /dev/null || code=$?
  if ! jq -e 'has("ok")' "$work/result.json" > /dev/null 2>&1; then
    echo "release-bundle-smoke: $check exited $code with no result: $(cat "$work/stderr")" >&2
    failed=1
  fi
done < "$work/checks"
[ "$failed" = 0 ] || { echo "release-bundle-smoke: $tag does not match its checks" >&2; exit 1; }
echo "release-bundle-smoke: $tag runs its $(wc -l < "$work/checks" | tr -d ' ') checks"
