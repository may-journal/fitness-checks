# 0018 Every Check Fails Its Own Example

## Why

I measure what each check says when it blocks, since every check ships a small example it fails.

## Measurement

checks whose example fails only them, with two or more findings

-

checks

## Requirements

1. Each check fails its own example
   1. GIVEN Developer has a check folder under `cmd`
      1. WHEN the suite runs on the folder's failing example
         1. THEN that check fails with two or more findings
         2. THEN no other check fails
      2. WHEN the folder holds no failing example
         1. THEN the test fails naming the folder
      3. WHEN a check stops at its first finding
         1. THEN one finding is enough
      4. WHEN a check cannot fail on a repo offline
         1. THEN the test names why it ships no example
2. Removed in 2026.12.18.1930: requirement 0001 holds that releases ship the example
