#!/bin/sh
# Bumps go.mod to the fitness-runner release VERSION, or the latest when empty, and opens its pull request.
# GH_TOKEN pushes the branch and opens the issue and pull request; GitHub signs the GraphQL commit.
set -eu
cd "$(dirname "$0")/.."

module=github.com/may-journal/fitness-runner/go
repo="${GITHUB_REPOSITORY:-may-journal/fitness-checks}"
want="v${VERSION#v}"
if [ "$want" = v ]; then
  want="$(GOPROXY=direct go list -m -f '{{.Version}}' "$module@latest")"
fi
case "$want" in
*-*)
  echo "engine-bump: $want is a prerelease, which is not bumped"
  exit 0
  ;;
esac
have="$(go list -m -f '{{.Version}}' "$module")"

# An older or equal release, such as a late dispatch, changes nothing. A
# prerelease in go.mod is older than its own release.
have_release="${have%%-*}"
newest="$(printf '%s\n%s\n' "$have_release" "$want" | sort -V | tail -n 1)"
if [ "$want" = "$have" ] || { [ "$newest" = "$have_release" ] && [ "$want" != "$have_release" ]; }; then
  echo "engine-bump: go.mod holds $have, which is not older than $want"
  exit 0
fi

branch="deps/fitness-runner-$want"
if [ -n "$(gh pr list --repo "$repo" --head "$branch" --state open --json number --jq '.[].number')" ]; then
  echo "engine-bump: $branch already has its pull request"
  exit 0
fi
# A run that failed after it made the branch left it behind, so this run starts it again.
if gh api "repos/$repo/branches/$branch" --silent 2>/dev/null; then
  gh api -X DELETE "repos/$repo/git/refs/heads/$branch" --silent
fi

if [ -n "${VERSION:-}" ]; then
  source="fitness-runner sent \`fitness-runner-released\` for $want"
else
  source="A hand start found $want as the latest fitness-runner release"
fi

GOPROXY=direct GOFLAGS=-mod=mod go get "$module@$want"
go mod tidy

now="$(date -u +%Y-%m-%d-%H%M)"
entry="changelog/$now-bump-fitness-runner.md"
title="build(deps): bump fitness-runner to $want"
# Every bump writes the same words, so the entry stays under the 50 tokens duplicate-code counts as a copy.
cat > "$entry" <<ENTRY
### $(date -u +%Y.%m.%d.%H%M)

> The checks build on fitness-runner $want.

- Build: bump fitness-runner from $have.
- Chore: tidy the module files.
- Chore: close the tracking issue.
ENTRY

base="$(git rev-parse HEAD)"
gh api "repos/$repo/git/refs" -f "ref=refs/heads/$branch" -f "sha=$base" --silent
jq -n --arg nwo "$repo" --arg branch "$branch" --arg oid "$base" --arg headline "$title" --arg entryPath "$entry" \
  --arg mod "$(base64 < go.mod | tr -d '\n')" --arg sum "$(base64 < go.sum | tr -d '\n')" --arg entry "$(base64 < "$entry" | tr -d '\n')" \
  '{query: "mutation($input: CreateCommitOnBranchInput!) { createCommitOnBranch(input: $input) { commit { url } } }",
    variables: {input: {branch: {repositoryNameWithOwner: $nwo, branchName: $branch}, expectedHeadOid: $oid,
      message: {headline: $headline},
      fileChanges: {additions: [{path: "go.mod", contents: $mod}, {path: "go.sum", contents: $sum}, {path: $entryPath, contents: $entry}]}}}}' |
  gh api graphql --input - --silent

# One open issue tracks the engine bump, as Dependabot's bump issue did.
issue_title="Bump fitness-runner"
issue="$(gh issue list --repo "$repo" --state open --search "in:title $issue_title" --json number,title \
  --jq ".[] | select(.title == \"$issue_title\") | .number" | head -n 1)"
if [ -z "$issue" ]; then
  url="$(gh issue create --repo "$repo" --title "$issue_title" --body "A fitness-runner release is out; its bump pull request closes this.")"
  issue="${url##*/}"
fi

gh pr create --repo "$repo" --base main --head "$branch" --title "$title" --body "> The checks build on fitness-runner $want.

## Background

Closes #$issue. $source, and scripts/engine-bump.sh bumped \`go.mod\` from $have.

## Changelog

- [Changelog entry](https://github.com/$repo/blob/$branch/$entry)"

# This bump replaces each older open one, which would conflict once either merged.
gh pr list --repo "$repo" --state open --search "head:deps/fitness-runner-" --json number,headRefName \
  --jq '.[] | "\(.number) \(.headRefName)"' |
  while read -r number head; do
    old="${head#deps/fitness-runner-}"
    newer="$(printf '%s\n%s\n' "$old" "$want" | sort -V | tail -n 1)"
    if [ "$head" != "$old" ] && [ "$old" != "$want" ] && [ "$newer" = "$want" ]; then
      gh pr close "$number" --repo "$repo" --delete-branch --comment "The bump to $want replaces this one."
    fi
  done
