# 0001 No Check Grows Slower Than Main

## Why

I run fitness on every change because it is fast. A pull request that slows a check fails before it merges, so the suite never creeps slower.

## Measurement

Checks within their limit over main

-

Checks the pull request ran

## Requirements

1. The check declares its keys
   1. GIVEN Developer installs the checks
      1. WHEN the check explains itself
         1. THEN it lists `perfMarginPct` with 10
         2. THEN it lists `perfMarginMs` with 50
         3. THEN it lists `perfNewCheckMs` with 500
2. An ordinary run judges nothing
   1. GIVEN Developer has a repo
      1. WHEN the check runs without `--reports`
         1. THEN it passes judging nothing
3. A slower check fails
   1. GIVEN CI saved main's reports
   2. GIVEN CI saved the pull request's reports
      1. WHEN a check's median passes its limit
         1. THEN it fails naming the check
         2. THEN it names both medians with the limit
         3. THEN it says why the rule exists
         4. THEN it names the next step
      2. WHEN every check stays within its limit
         1. THEN it passes showing the median table
      3. WHEN `.fitnessrc.json` sets the margins
         1. THEN the limit follows them
      4. WHEN main's runner records no CPU time
         1. THEN it compares both sides' wall time
         2. THEN the table names wall time
      5. WHEN some of main's reports miss a check the pull request ran
         1. THEN it fails naming the check they miss
         2. THEN it says why each check needs main's number
         3. THEN it asks main's runner to report it
      6. WHEN no main report lists a check the pull request ran
         1. THEN it passes while its median fits `perfNewCheckMs`
         2. THEN it fails past that cap saying why new checks have one
4. A broken reports folder fails
   1. GIVEN CI passes `--reports`
      1. WHEN a side's reports are missing
         1. THEN it fails naming what is missing
         2. THEN it names the next step
5. GitHub shows the table
   1. GIVEN the check runs under GitHub Actions
   2. GIVEN the event is a pull request
      1. WHEN it judges the reports
         1. THEN it writes the table to the step summary
         2. THEN its one comment folds the table under the overview
         3. THEN the next run edits that comment
         4. THEN a failure's annotation names no file
