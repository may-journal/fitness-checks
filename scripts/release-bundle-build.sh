#!/bin/sh
# Builds every check at HEAD into one bundle per platform with `fitness bundle`, plus <tag>.checks.json naming each check's release version.
# Usage: scripts/release-bundle-build.sh <tag> <out-dir>, where the tag is fitness-bundle-vX.Y.Z.
set -eu
here="$(cd "$(dirname "$0")" && pwd)"
cd "$(git rev-parse --show-toplevel)"

tag="${1:?usage: scripts/release-bundle-build.sh <tag> <out-dir>}"
out="${2:?usage: scripts/release-bundle-build.sh <tag> <out-dir>}"
checks="$("$here/release-bundle-checks.sh" HEAD)"
# A bundle holds only released checks, so each matches a release of its own.
missing="$(printf '%s\n' "$checks" | awk 'NF < 2 { print $1 }')"
[ -z "$missing" ] || { echo "release-bundle-build: no release yet for: $missing" >&2; exit 1; }
rm -rf "$out"
mkdir -p "$out"

# The fitness that go.mod pins writes <tag>-<os>-<arch>.tar and its .sha256 per platform, each holding the program and its check index.
engine="$(go list -m -f '{{.Version}}' github.com/may-journal/fitness-runner/go)"
go run "github.com/may-journal/fitness-runner/go/cmd/fitness@$engine" bundle --version "${tag#fitness-bundle-}" --module . --out "$out"
for platform in linux-amd64 linux-arm64 darwin-amd64 darwin-arm64; do
  for file in "$tag-$platform.tar" "$tag-$platform.tar.sha256"; do
    [ -s "$out/$file" ] || { echo "release-bundle-build: fitness bundle wrote no $file" >&2; exit 1; }
  done
done
printf '%s\n' "$checks" | jq -nR '{checks: [inputs | split(" ") | {key: .[0], value: .[1]}] | from_entries}' > "$out/$tag.checks.json"
