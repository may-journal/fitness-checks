# 0001 Checks Release And Install On Their Own

## Why

I take one check's fix without the others. Each check builds and tests alone, with a version and notes of its own, and one index lists them all.

## Measurement

Checks that build and test alone, carry their own version and appear in the release index

-

Checks

## Requirements

1. Checks stand alone
   1. GIVEN Developer has every check folder
      1. WHEN each check is built alone
         1. THEN it holds no engine or other check's code
         2. THEN code two checks share sits under `internal`
         3. THEN it describes itself plus key defaults of any type
         4. THEN fitness runs it
2. CI tests changes
   1. GIVEN Developer changes a check in a sample repo
   2. GIVEN its tests change
   3. GIVEN a shared helper changes
   4. GIVEN `go.mod` changes
      1. WHEN CI picks the checks to test
         1. THEN it tests only checks the change can alter
      2. WHEN CI splits the suite into jobs
         1. THEN each root test runs once
         2. THEN a changed check's folder runs once
         3. THEN the slowest folders land in different shares
         4. THEN each share fits its step budget of at least two minutes
      3. WHEN a check is deleted
         1. THEN no recorded time names it
3. Releases follow commits
   1. GIVEN Developer has sample commits
      1. WHEN the release workflow plans releases
         1. THEN each changed check gets its commits' bump
         2. THEN no other check releases
4. Removed in 2026.12.30.1711: bundles ship archives
5. Removed in 2026.12.30.1711: major tags stopped
6. The index lists every check
   1. GIVEN Developer has a published index plus bundle tags
      1. WHEN the release workflow builds the release index
         1. THEN it keeps the releases a check made on its own
         2. THEN it names a check that only a bundle holds
         3. THEN an index it cannot read stops the run
7. Removed in 2026.12.07.0200: the binary size limit is gone
8. READMEs name checks
   1. GIVEN Developer has each check's README
      1. WHEN a test reads it
         1. THEN it holds its name plus summary plus links
9. Each check keeps its own version
   1. GIVEN Developer has a commit that changes one check
      1. WHEN the release workflow tags the changed checks
         1. THEN its tag lists only its commits
         2. THEN a first tag says so
         3. THEN a failed plan tags nothing
