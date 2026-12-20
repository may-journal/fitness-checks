#!/bin/sh
# Prints "<check> <version>" per check folder at a commit, the version its newest reachable release tag names, or none for an unreleased check.
# Usage: scripts/release-bundle-checks.sh <commit>, whose bundle holds exactly these versions.
set -eu
cd "$(git rev-parse --show-toplevel)"

commit="${1:?usage: scripts/release-bundle-checks.sh <commit>}"
tags="$(git tag -l 'fitness-check-*' --merged "$commit" --sort=-v:refname | grep -E '^fitness-check-[a-z0-9-]+-v[0-9]+\.[0-9]+\.[0-9]+$' || true)"
git ls-tree --name-only "$commit" cmd/ | sed -n 's|^cmd/fitness-check-||p' | while read -r check; do
  # The tags list newest first, so the first match is the newest release.
  version="$(printf '%s\n' "$tags" | sed -n "s/^fitness-check-$check-v\([0-9]*\.[0-9]*\.[0-9]*\)\$/\1/p" | head -n 1)"
  echo "$check $version"
done
