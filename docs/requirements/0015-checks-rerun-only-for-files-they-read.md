# 0015 Checks Rerun Only For Files They Read

## Why

I edit a doc and get my verdict in a second, since only the checks that read it start again.

## Measurement

checks started again by an edit to a file they read

-

checks started again by an edit

## Requirements

1. Programs name every file they read
   1. GIVEN Developer has every check program the repo builds
      1. WHEN a file changes that a check never reads
         1. THEN the check's patterns leave that file out
         2. THEN the check requires no whole repo
2. Removed in 2026.12.07.0000: Go checks keep no pass between runs
3. Markdown owners are catalog checks
   1. GIVEN Developer has the checks that declare the Markdown files they own
      1. WHEN the owner test reads each declaration
         1. THEN it names a check folder under cmd
         2. THEN no two owners name the same page
      2. WHEN an agent instruction file such as a nested `AGENTS.md` or a skill is looked up
         1. THEN a catalog check owns it
         2. THEN a copy in a test folder is owned as a fixture
         3. THEN no check owns a runbook or other extra page in a skill folder
