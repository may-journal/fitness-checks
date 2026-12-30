#!/bin/sh
# cspell:ignore ltrimstr rtrimstr slurpfile
# Prints index.json, the format releaseIndex in cmd/fitness-check-agent-rules-enforced/github.go documents, from the published index and the bundle tags.
# Usage: scripts/release-index.sh <published.json>, run where every bundle tag is; {} starts a new index.
set -eu

published="${1:?usage: scripts/release-index.sh <published.json>}"
repository="${GITHUB_REPOSITORY:-may-journal/fitness-checks}"
# An index nobody can read stops the run, since a new one would drop the check releases only it lists.
jq -e 'type == "object"' "$published" > /dev/null || { echo "release-index: cannot read the published index $published" >&2; exit 1; }
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

# The index keeps the newest bundle of each major, the only one a major pin selects.
git tag -l 'fitness-bundle-v*' --sort=v:refname | grep -E '^fitness-bundle-v[0-9]+\.[0-9]+\.[0-9]+$' |
  awk -F '[v.]' '{ newest[$2] = $0 } END { for (major in newest) print newest[major] }' > "$work/tags"
# Every repo installs from the bundle entry, so a checkout without the tags must not drop it.
[ -s "$work/tags" ] || jq -e '.bundle == null' "$published" > /dev/null ||
  { echo "release-index: this checkout has no bundle tag, but the published index lists a bundle" >&2; exit 1; }
# Only a bundle the published index lacks is read from GitHub.
while read -r tag; do
  if jq -ce --arg version "${tag#fitness-bundle-v}" '.bundle.versions[$version] | select(. != null)' "$published"; then
    continue
  fi
  gh api "repos/$repository/releases/tags/$tag" < /dev/null > "$work/release.json"
  url="$(jq -er --arg name "$tag.checks.json" '.assets[] | select(.name == $name) | .browser_download_url' "$work/release.json")"
  curl -fsSL --retry 3 -o "$work/checks.json" "$url"
  jq -c --slurpfile held "$work/checks.json" '.tag_name as $tag | {tag: $tag, checks: $held[0].checks,
    artifacts: ([.assets[] | select(.name | endswith(".tar"))
      | {key: (.name | ltrimstr($tag + "-") | rtrimstr(".tar")),
         value: {url: .browser_download_url, sha256: (.digest | ltrimstr("sha256:")), size}}] | from_entries)}' "$work/release.json"
done < "$work/tags" > "$work/bundles"

# A check that released on its own keeps that entry. A newer one has only its name and version, since fitness installs it from a bundle.
jq --arg repository "$repository" --slurpfile bundles "$work/bundles" '
  def version: .tag | ltrimstr("fitness-bundle-v");
  ($bundles | sort_by(version | split(".") | map(tonumber))) as $kept
  | ([$kept[].checks | map_values({latest: ., majors: {}, versions: {}})] | add // {}) as $bundled
  | {format: 1, repository: $repository,
     checks: ($bundled + ((.checks // {}) | with_entries(select(.value.versions | length > 0))))}
  | if ($kept | length) == 0 then . else . + {bundle: {
      latest: ($kept[-1] | version),
      majors: ($kept | map({key: (version | split(".")[0]), value: version}) | from_entries),
      versions: ($kept | map({key: version, value: .}) | from_entries)}} end' "$published"
