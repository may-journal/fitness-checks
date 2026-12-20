#!/bin/sh
# Builds the bundle release-bundle-plan.sh names, proves it on this platform and publishes it on HEAD, finishing a draft a failed run left.
# Usage: scripts/release-bundle-publish.sh <tag>, whose notes list each check version it holds.
set -eu
here="$(cd "$(dirname "$0")" && pwd)"
cd "$(git rev-parse --show-toplevel)"

tag="${1:?usage: scripts/release-bundle-publish.sh <tag>}"
out="out/release/$tag"
"$here/release-bundle-build.sh" "$tag" "$out"
"$here/release-bundle-smoke.sh" "$tag" "$out"

notes="$out.md"
jq -r '.checks | to_entries[] | "- \(.key) \(.value)"' "$out/$tag.checks.json" > "$notes"
# gh uploads the bundle to a draft and publishes it last, hiding it until then.
# The bundle never becomes the latest release, which stays a check's.
if gh release view "$tag" > /dev/null 2>&1; then
  gh release upload "$tag" "$out"/* --clobber
  gh release edit "$tag" --draft=false --latest=false --target "$(git rev-parse HEAD)" --notes-file "$notes"
else
  gh release create "$tag" "$out"/* --target "$(git rev-parse HEAD)" --latest=false --title "$tag" --notes-file "$notes"
fi
