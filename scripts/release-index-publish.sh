#!/bin/sh
# Uploads index.json to the fixed release fitness-check-index, which an installer reads at a stable URL.
# The release is created on the first run and keeps its one asset current after that.
set -eu
here="$(cd "$(dirname "$0")" && pwd)"
cd "$(git rev-parse --show-toplevel)"

out="out/index"
rm -rf "$out"
mkdir -p "$out/published"
tag="fitness-check-index"
# GitHub made the new bundle's tag, so this checkout does not have it yet.
git fetch --quiet --tags origin
if gh release view "$tag" > /dev/null 2>&1; then
  gh release download "$tag" --pattern index.json --dir "$out/published"
  "$here/release-index.sh" "$out/published/index.json" > "$out/index.json"
  gh release upload "$tag" "$out/index.json" --clobber
else
  echo '{}' > "$out/published/index.json"
  "$here/release-index.sh" "$out/published/index.json" > "$out/index.json"
  gh release create "$tag" "$out/index.json" --target "$(git rev-parse HEAD)" --latest=false \
    --title "Release index" --notes "index.json names each check and resolves each major version to one bundle and its archives."
fi
