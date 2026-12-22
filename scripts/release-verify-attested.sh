#!/bin/sh
# Downloads each archive back from its release and fails unless GitHub proves this repo's release workflow attested it.
# Usage: scripts/release-verify-attested.sh <archive>..., each named <tag>-<os>-<arch>.tar or .tar.gz; a pattern that matched nothing is skipped, and any other missing file fails.
set -eu
repo="${GITHUB_REPOSITORY:?the repo whose releases to read, as owner/name}"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

verified=0
for file; do
  # A glob that matched nothing stays as written; any other missing path fails.
  case "$file" in
  *"*"*) [ -e "$file" ] || continue ;;
  *) [ -e "$file" ] || { echo "release-verify-attested: no archive $file" >&2; exit 1; } ;;
  esac
  name="$(basename "$file")"
  base="${name%.gz}"
  base="${base%.tar}"
  tag="${base%-*-*}"
  gh release download "$tag" --repo "$repo" --pattern "$name" --dir "$work" --clobber
  gh attestation verify "$work/$name" --repo "$repo" --signer-workflow "$repo/.github/workflows/release.yml" ||
    { echo "release-verify-attested: GitHub cannot prove $repo's release workflow attested published $name" >&2; exit 1; }
  verified=$((verified + 1))
done
[ "$verified" -gt 0 ] || { echo "release-verify-attested: no archive to verify" >&2; exit 1; }
echo "release-verify-attested: GitHub proves this repo's release workflow attested all $verified published archives"
