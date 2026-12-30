#!/bin/sh
# Tags HEAD with each tag release-plan.sh prints, whose message lists the commits that changed the check since its last release.
# Usage: scripts/release-tag.sh, which only tags this checkout; release-bundle-publish.sh pushes the tags.
set -eu
here="$(cd "$(dirname "$0")" && pwd)"
cd "$(git rev-parse --show-toplevel)"

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
# The plan goes to a file, since a pipe would hide its failure and release nothing.
"$here/release-plan.sh" > "$work/plan"
jq -r '.[]' "$work/plan" > "$work/tags"
while read -r tag; do
  component="${tag%-v*}"
  last="$(git tag -l "$component-v[0-9]*.[0-9]*.[0-9]*" --sort=-v:refname | head -n 1)"
  if [ -z "$last" ]; then
    echo "First release of $component on its own line." > "$work/notes"
  else
    # Checks last released on one commit share its changed-checks.sh lines, worked out once.
    base="$(git rev-parse "$last^{commit}")"
    [ -f "$work/$base" ] || "$here/changed-checks.sh" --each "$base" < /dev/null > "$work/$base"
    "$here/check-commits.sh" "${component#fitness-check-}" < "$work/$base" | sed 's/^/- /' > "$work/notes"
  fi
  git -c user.name="${GITHUB_ACTOR:-release}" -c user.email="${GITHUB_ACTOR:-release}@users.noreply.github.com" \
    tag --no-sign -a "$tag" -F "$work/notes"
  echo "$tag"
done < "$work/tags"
