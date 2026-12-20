# 0001 A Fix Has A Failing Test

## Why

I fix a bug, and a test that fails without the fix keeps it fixed.

## Measurement

fix PRs whose changed test fails on the base commit or that state why none can

-

fix PRs

## Requirements

1. A fix PR's test must fail on the base commit
   1. GIVEN Developer has a `fix(scope):` PR changing a Go test
      1. WHEN the test fails only on the base
         1. THEN the check passes
      2. WHEN every changed test passes on the base
         1. THEN it fails naming how each ended
      3. WHEN one fails on the head
         1. THEN it fails naming the test
      4. WHEN the test does not build on the base
         1. THEN it fails naming it as not built
2. A fix PR without a runnable test blocks
   1. GIVEN Developer has a fix PR with no test the check can run
      1. WHEN the check runs
         1. THEN it fails naming the PR
         2. THEN it names `requirements.testCommand` beside the opt-out
3. A fix PR opts out with a reason
   1. GIVEN Developer has a fix PR that changes no test
      1. WHEN it states `No failing test:` with a reason
         1. THEN the check passes
      2. WHEN that line gives no reason
         1. THEN the check fails
4. Only fix PRs count
   1. GIVEN Developer has a PR not titled `fix`
      1. WHEN the check runs
         1. THEN it passes running no test
5. A run with no PR passes
   1. GIVEN Developer runs the check with no PR
      1. WHEN the check runs
         1. THEN it passes
6. Other languages run the test command
   1. GIVEN Developer has a fix PR changing a JavaScript test
      1. WHEN it fails only on the base
         1. THEN the check passes
      2. WHEN it passes on the base
         1. THEN it fails naming its ID as passed
      3. WHEN it fails on the head
         1. THEN it fails naming its ID as failed
      4. WHEN it does not build on the base
         1. THEN it fails naming its ID as not built
7. Swift app fixes wait for the app
   1. GIVEN Developer has a fix PR changing a Swift test
      1. WHEN it runs on GitHub's machines
         1. THEN it reports info naming where it is judged
