# 0001 Bash Commands Run Checked In Scripts

## Why

An agent's script lives in the repo's `scripts/` folder, so I can review it and run it again.

## Measurement

Bash commands that run only checked-in scripts

-

Bash commands an agent runs

## Requirements

1. Fails inline interpreter code
   1. GIVEN Developer has an agent about to run a Bash command
      1. WHEN the command feeds an interpreter inline code behind any wrapper or condition
         1. THEN it fails with why plus the next step
2. Fails a script written outside `scripts/`
   1. GIVEN Developer has an agent about to write a file from Bash
      1. WHEN the file is a script outside `scripts/` however it is redirected
         1. THEN it fails naming the file with the next step
3. Passes checked-in scripts with data files
   1. GIVEN Developer has an agent about to run a Bash command
      1. WHEN the command runs a checked-in file or module
         1. THEN it passes
         2. THEN a version flag passes
         3. THEN a data file it writes passes
4. Reads its settings from `.fitnessrc.json`
   1. GIVEN Developer has `noInlineScripts` keys in `.fitnessrc.json`
      1. WHEN an agent runs a Bash command
         1. THEN the keys decide which commands count as throwaway scripts
         2. THEN a key of the wrong type keeps the defaults
