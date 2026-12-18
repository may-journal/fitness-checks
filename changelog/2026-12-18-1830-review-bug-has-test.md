### 2026.12.18.1830

> A bug someone names in review blocks the PR until a test that fails without the fix covers it.

- Feat: the new `review-bug-has-test` check reads a PR's inline review comments and treats each one marked `<!-- fitness:review-bug -->` as a bug.
- Feat: a reply clears the bug by naming a Go test the PR adds or changes that fails on the base commit.
- Feat: a reply of `Not a bug:` with a reason clears a finding that is not a bug.
- Test: requirement 0001 of `review-bug-has-test` fixes a Go bug in a PR and replays its review comments through `gh`.
