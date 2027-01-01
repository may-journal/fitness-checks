# 0022 Picking Tests Stays Cheap

## Why

I commit many files as readily as one, since finding the tests they need takes no longer.

## Measurement

git calls that pick the tests of a commit

-

changed Swift files in the commit

## Requirements

1. Many files cost no more git calls than one
   1. GIVEN Developer has a Swift app whose `.fitnessrc.json` names its test folders
      1. WHEN Developer commits many test files at once
         1. THEN every changed file's test runs
         2. THEN git starts as often as for a single file
2. The coverage map costs no git call
   1. GIVEN Developer has a Swift app with a Storybook coverage map
      1. WHEN Developer commits a file that only the map names
         1. THEN the mapped test runs
         2. THEN git starts as often as without the map
