# 0012 Requirement Tests Run

## Why

I run the requirement tests before a push, so a failing test stops the push like any other check.

## Measurement

failed requirement tests the check names

-

failed requirement tests

## Requirements

1. Removed in 2026.12.14.2110: moved to the requirement-tests check's own requirements
2. The help says how to name the test folders
   1. GIVEN Developer looks for the settings of the tests
      1. WHEN `fitness explain requirements` runs
         1. THEN it lists `requirements.testFolders`
         2. THEN it says what each entry holds
