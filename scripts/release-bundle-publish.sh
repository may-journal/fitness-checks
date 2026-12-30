#!/bin/sh
# Builds and proves the bundle release-bundle-plan.sh names, then pushes HEAD's check tags and publishes it.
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
# One push carries every check tag, so GitHub counts no API request per check.
# The tags go first, so a rerun after a failed upload plans the same bundle.
tags="$(git tag -l 'fitness-check-*-v[0-9]*.[0-9]*.[0-9]*' --points-at HEAD)"
[ -z "$tags" ] || printf 'refs/tags/%s\n' $tags | xargs git push --quiet --atomic origin
# gh uploads to a draft and publishes it last, so a rerun finishes the draft a failed run left.
if gh release view "$tag" > /dev/null 2>&1; then
  gh release upload "$tag" "$out"/* --clobber
  gh release edit "$tag" --draft=false --latest --target "$(git rev-parse HEAD)" --notes-file "$notes"
else
  gh release create "$tag" "$out"/* --target "$(git rev-parse HEAD)" --latest --title "$tag" --notes-file "$notes"
fi
