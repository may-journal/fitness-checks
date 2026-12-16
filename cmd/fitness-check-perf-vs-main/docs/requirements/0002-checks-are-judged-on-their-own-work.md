# 0002 Checks Are Judged On Their Own Work

## Why

A check that waits on a tool, such as git or gh, pays for the tool's round trip. I judge the check's own CPU time, so a slow tool never fails a pull request.

## Measurement

Checks judged on their own CPU time

-

Checks the pull request ran

## Requirements

1. Own CPU time is judged
   1. GIVEN CI saved reports with each check's own CPU time
      1. WHEN a check grows only in its tool calls
         1. THEN it passes
         2. THEN the table names own CPU time
         3. THEN the table shows its tool calls with their time
2. CPU time stands in for own CPU time
   1. GIVEN a report lacks own CPU time
      1. WHEN the check compares the reports
         1. THEN it compares CPU time
         2. THEN it says no own CPU time was reported
