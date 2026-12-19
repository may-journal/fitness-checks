# 0001 A Fix Has A Failing Test

## Why

I fix a bug, and a test that fails without the fix keeps it fixed.

## Measurement

fix PRs whose changed test fails on the base commit or that state why none can

-

fix PRs

## Requirements

1. A fix PR's test must fail on the base commit
   1. GIVEN Developer has a PR titled `fix(scope):` that changes a Go test
      1. WHEN the test fails only on the base commit
         1. THEN the check passes
      2. WHEN every changed test passes on the base commit
         1. THEN the check fails naming how each test ended there
      3. WHEN a changed test fails on the head
         1. THEN the check fails naming the test
      4. WHEN the test does not build on the base commit
         1. THEN the check fails saying it did not build or run there
2. A fix PR without a test blocks
   1. GIVEN Developer has a fix PR that adds or changes no Go test
      1. WHEN the check runs
         1. THEN it fails naming the PR
         2. THEN it names both ways to clear it
3. A fix PR opts out with a reason
   1. GIVEN Developer has a fix PR that adds or changes no Go test
      1. WHEN its description says `No failing test:` with a reason
         1. THEN the check passes
      2. WHEN that line gives no reason
         1. THEN the check fails
4. Only fix PRs count
   1. GIVEN Developer has a PR whose title does not start with `fix`
      1. WHEN the check runs
         1. THEN it passes without running a test
5. A run with no PR passes
   1. GIVEN Developer runs the check without `--pr` or a GitHub event
      1. WHEN the check runs
         1. THEN it passes
