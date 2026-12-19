# 0001 Requirement Tests Run In The Tests Stage

## Why

I run the requirement tests before a push, so a failing test stops the push, and a suite of minutes still finishes.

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
