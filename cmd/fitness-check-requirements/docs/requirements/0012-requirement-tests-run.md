# 0012 Requirement Tests Run

## Why

I run the requirement tests before a push, so a failing test stops the push like any other check.

## Measurement

failed requirement tests the check names

-

failed requirement tests

## Requirements

1. Tests run before a push
   1. GIVEN Developer has a repo whose `.fitnessrc.json` sets `requirements.testCommand`
      1. WHEN each doc maps to its test
         1. THEN the check runs the command
      2. WHEN the command passes
         1. THEN it passes
      3. WHEN the command fails
         1. THEN it fails naming each failed test
      4. WHEN the run is in GitHub Actions or the commit hook
         1. THEN the command does not run
         2. THEN it reports info that it did not run
