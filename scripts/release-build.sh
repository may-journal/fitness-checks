#!/bin/sh
# Builds the check a release tag names for four platforms, stripped, into a tar and gzip with checksums, plus <tag>.describe.json and <tag>.failing.txtar.
# Usage: scripts/release-build.sh <tag> <out-dir>, with archives named <tag>-<os>-<arch>.
# cspell:ignore trimpath buildvcs ldflags
set -eu
cd "$(dirname "$0")/.."

tag="$1"
out="$2"
component="${tag%-v*}"
[ -d "cmd/$component" ] || { echo "release-build: no folder cmd/$component for tag $tag" >&2; exit 1; }
rm -rf "$out"
mkdir -p "$out"
# A pattern or requirement the engine rejects stops the release before any build.
go run "./cmd/$component" --describe | go run ./scripts/describe-patterns "$tag"

host="$(go env GOOS)/$(go env GOARCH)"
# build <os/arch> builds, archives and sums the program for one platform.
build() {
  os="${1%/*}"
  arch="${1#*/}"
  work="$(mktemp -d)"
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath -buildvcs=false -ldflags="-s -w" \
    -o "$work/$component" "./cmd/$component"
  # The describe line comes from the shipped program the host can run.
  if [ "$1" = "$host" ]; then
    "$work/$component" --describe > "$out/$tag.describe.json"
  fi
  archive="$tag-$os-$arch.tar"
  COPYFILE_DISABLE=1 tar -C "$work" -cf "$out/$archive" "$component"
  gzip -9 -n -k "$out/$archive"
  (cd "$out" && shasum -a 256 "$archive" > "$archive.sha256" && shasum -a 256 "$archive.gz" > "$archive.gz.sha256")
  rm -rf "$work"
}
# The platforms build at once, and any that fails fails the release.
pids=""
for platform in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64; do
  build "$platform" &
  pids="$pids $!"
done
failed=0
for pid in $pids; do
  wait "$pid" || failed=1
done
[ "$failed" = 0 ] || { echo "release-build: a platform build failed" >&2; exit 1; }
[ -s "$out/$tag.describe.json" ] || go run "./cmd/$component" --describe > "$out/$tag.describe.json"
# The check's failing example ships beside it, so a tool can run the check on a known failure.
example="cmd/$component/testdata/failing.txtar"
[ ! -f "$example" ] || cp "$example" "$out/$tag.failing.txtar"
