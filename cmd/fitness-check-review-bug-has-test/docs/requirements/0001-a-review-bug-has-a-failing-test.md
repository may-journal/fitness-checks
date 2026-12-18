# 0001 A Review Bug Has A Failing Test

## Why

I fix a bug someone names in review, and a test keeps it fixed. A bug named, deferred and shipped never merges.

## Measurement

review bugs that a test failing before the fix covers or a reviewer cleared

-

review bugs

## Requirements

1. A review bug's test must fail before the fix
   1. GIVEN Developer has a review bug whose reply names a test
      1. WHEN the PR adds a test that fails before the fix
         1. THEN the check passes
      2. WHEN that test passes before the fix
         1. THEN the check fails naming the test
      3. WHEN the PR leaves the test unchanged
         1. THEN the check fails saying the PR does not change it
      4. WHEN the test fails after the fix too
         1. THEN the check fails saying it does not pass on the branch
2. A review bug without a test blocks
   1. GIVEN Developer has a review bug no reply answers
      1. WHEN the check runs
         1. THEN it fails naming where the comment sits
         2. THEN it names both ways to clear it
3. A reviewer clears a finding that is not a bug
   1. GIVEN Developer has a review bug
      1. WHEN a reviewer replies `Not a bug:` with a reason
         1. THEN the check passes
      2. WHEN the reply gives no reason or comes from the PR's author
         1. THEN the check fails
4. Only marked comments count
   1. GIVEN Developer has a PR whose review comments carry no marker
      1. WHEN the check runs
         1. THEN it passes without running a test
5. A run with no PR passes
   1. GIVEN Developer runs the check without `--pr` or a GitHub event
      1. WHEN the check runs
         1. THEN it passes
6. Before the fix is the commit the bug was named on
   1. GIVEN Developer has a review bug in code the PR adds
      1. WHEN a reply names a test that fails on the commit the bug was named on
         1. THEN the check passes
      2. WHEN GitHub names no such commit
         1. THEN the check runs the test on the merge base
