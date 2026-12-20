#!/bin/sh
# Proves a built bundle on this platform runs every check it holds, each matching its own release.
# Usage: scripts/release-bundle-smoke.sh <tag> <out-dir>, after release-bundle-build.sh; gh reads each check release's describe line.
set -eu

tag="${1:?usage: scripts/release-bundle-smoke.sh <tag> <out-dir>}"
out="$(cd "${2:?usage: scripts/release-bundle-smoke.sh <tag> <out-dir>}" && pwd)"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
mkdir -p "$work/unpacked" "$work/release" "$work/repo"
tar -xf "$out/$tag-$(go env GOOS)-$(go env GOARCH).tar" -C "$work/unpacked"
program="$work/unpacked/fitness-bundle"
[ -x "$program" ] || { echo "release-bundle-smoke: $tag holds no fitness-bundle program" >&2; exit 1; }
# Each check runs on an empty repo, where it judges nothing and must still answer, even that it could not judge.
git -C "$work/repo" init -q
git -C "$work/repo" -c user.name=t -c user.email=t@t commit -q --allow-empty -m empty

# The describe fields the release index copies are the ones that decide where a check runs.
pick='{name, files, exclude, needs, requires} | with_entries(select(.value != null and .value != "" and .value != []))'
failed=0
jq -r '.checks | to_entries[] | "\(.key) \(.value)"' "$out/$tag.checks.json" > "$work/checks"
# A loop fed from a file, not a pipe, so a failed download stops the script.
while read -r check version; do
  own="fitness-check-$check-v$version"
  gh release download "$own" --pattern "$own.describe.json" --dir "$work/release" --clobber
  want="$(jq -cS "$pick" "$work/release/$own.describe.json")"
  got="$("$program" check "$check" --describe | jq -cS "$pick")" || got="no describe line"
  if [ "$got" != "$want" ]; then
    echo "release-bundle-smoke: $check describes $got in the bundle, but $want in $own" >&2
    failed=1
  fi
  code=0
  "$program" check "$check" --root "$work/repo" > "$work/result.json" 2> "$work/stderr" < /dev/null || code=$?
  if ! jq -e 'has("ok")' "$work/result.json" > /dev/null 2>&1; then
    echo "release-bundle-smoke: $check exited $code with no result: $(cat "$work/stderr")" >&2
    failed=1
  fi
done < "$work/checks"
[ "$failed" = 0 ] || { echo "release-bundle-smoke: $tag does not match its checks' releases" >&2; exit 1; }
echo "release-bundle-smoke: $tag runs its $(wc -l < "$work/checks" | tr -d ' ') checks"
