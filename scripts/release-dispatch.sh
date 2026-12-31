#!/bin/sh
# Tells the org's settings repo that a check release published, so it reruns the fitness suite on runs that started before now.
# It needs a GH_TOKEN that may dispatch there, and outside Actions a GITHUB_REPOSITORY_OWNER or DISPATCH_REPOSITORY too.
set -eu
repo="${DISPATCH_REPOSITORY:-${GITHUB_REPOSITORY_OWNER:?}/.github}"
gh api -X POST "repos/$repo/dispatches" -f event_type=fitness-check-released -f "client_payload[released_at]=$(date -u +%Y-%m-%dT%H:%M:%SZ)" --silent
