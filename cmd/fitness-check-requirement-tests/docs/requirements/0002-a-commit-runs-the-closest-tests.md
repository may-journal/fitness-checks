# 0002 A Commit Runs The Closest Tests

## Why

I commit without a long wait, since only the tests that say the most about my change run. A push runs them all.

## Measurement

commits that run at most 60 requirement tests

-

commits that run requirement tests

## Requirements

1. The coverage map picks tests where no page does
   1. GIVEN Developer has a Swift app whose Storybook coverage map is `docs/requirements/coverage.json`
      1. WHEN a changed file is on no page
         1. THEN the ten mapped tests that run the fewest files run
      2. WHEN a page draws the changed file
         1. THEN the map adds no test
      3. WHEN the map is missing or damaged or older than the commit
         1. THEN the tests that the code names still run
2. A commit never runs every test
   1. GIVEN Developer has changed files that need more than 60 tests
      1. WHEN Developer commits them
         1. THEN 60 tests run
         2. THEN those in changed test files go first
         3. THEN those of pages go before mapped ones
         4. THEN info says how many are left to a push
      2. WHEN `fitness requirement-tests --changed` runs before the commit
         1. THEN the same 60 tests run
