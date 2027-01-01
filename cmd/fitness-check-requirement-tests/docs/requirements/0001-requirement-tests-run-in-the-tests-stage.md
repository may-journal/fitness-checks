# 0001 Requirement Tests Run In The Tests Stage

## Why

I run the requirement tests before a push, so a failing test stops the push, and a suite of minutes still finishes. A commit runs only the few it needs, so I hear of a break sooner.

## Measurement

failed requirement tests the check names

-

failed requirement tests

## Requirements

1. Tests run before a push
   1. GIVEN Developer has a repo whose `.fitnessrc.json` sets `requirements.testCommand`
      1. WHEN `fitness requirement-tests` runs
         1. THEN the check runs the command with `sh` from the repo root
      2. WHEN the command passes
         1. THEN it passes
      3. WHEN the command fails
         1. THEN it fails naming each failed test
      4. WHEN the run is in GitHub Actions or the commit hook
         1. THEN the command does not run
         2. THEN it reports info that it did not run
2. The tests run in the tests stage
   1. GIVEN Developer sets `requirements.testCommand`
      1. WHEN `fitness explain requirement-tests` runs
         1. THEN it names the tests stage
      2. WHEN `fitness requirements` runs alone
         1. THEN the command does not run
3. A commit runs only the changed files' tests
   1. GIVEN Developer has a Swift app whose `requirements.testFolders` names the test folders
      1. WHEN Developer commits a test file
         1. THEN each command for its folder gets that file's tests in `$TESTS`
      2. WHEN Developer commits an app file
         1. THEN the tests of the Storybook pages that draw it run
         2. THEN a `#Preview` of an acceptance or its WHEN counts as a page
      3. WHEN no page draws the file
         1. THEN the tests of the nearest files that use it run
      4. WHEN a test builds on one platform only
         1. THEN only the command for that platform runs it
      5. WHEN one of those tests fails
         1. THEN the commit stops
         2. THEN the check names the test
      6. WHEN no test covers the file
         1. THEN no test runs
         2. THEN info names the file
4. Developer runs the changed files' tests before a commit
   1. GIVEN Developer has files that differ from the last commit
      1. WHEN `fitness requirement-tests --changed` runs
         1. THEN the tests those files need run
         2. THEN a new test file's tests run too
      2. WHEN `.fitnessrc.json` names no test folders
         1. THEN it fails naming `requirements.testFolders`
      3. WHEN `requirements.testFolders` names a folder the repo lacks
         1. THEN it fails naming the folder
