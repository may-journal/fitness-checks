### 2026.12.18.1830

> A bug someone names in review blocks the PR until a test that fails without the fix covers it.

- Feat: the new `review-bug-has-test` check reads a PR's inline review comments and treats each one marked `<!-- fitness:review-bug -->` as a bug.
- Feat: a reply clears the bug by naming a changed Go test that passes on the branch and fails before the fix.
- Feat: before the fix is the commit the bug was named on, else the merge base with the PR's base branch.
- Feat: a reviewer other than the PR's author clears a finding by replying `Not a bug:` with a reason.
- Test: requirement 0001 of `review-bug-has-test` fixes Go bugs in a PR and replays its review comments through `gh`.
