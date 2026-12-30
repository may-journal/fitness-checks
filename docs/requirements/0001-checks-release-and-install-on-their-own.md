# 0001 Checks Release And Install On Their Own

## Why

I take one check's fix without the others. Each check builds, tests, releases and installs alone, small and listed in one index.

## Measurement

Checks that build, test and release alone and appear in the release index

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
4. Archives ship per platform
   1. GIVEN Developer tags one check
      1. WHEN the release workflow builds that check
         1. THEN it writes a stripped archive plus checksum per platform
5. Major tags follow releases
   1. GIVEN Developer has releases with moved or missing tags
      1. WHEN the release workflow moves the major tags
         1. THEN each points at its newest release
         2. THEN a refused move fails
6. The index lists new versions
   1. GIVEN Developer has published or draft releases
      1. WHEN the release workflow builds the release index
         1. THEN it lists each published check's newest version per major
         2. THEN each entry holds artifacts plus checksums plus describe fields
         3. THEN it fetches only new versions
7. Removed in 2026.12.07.0200: the binary size limit is gone
8. READMEs name checks
   1. GIVEN Developer has each check's README
      1. WHEN a test reads it
         1. THEN it holds its name plus summary plus links
