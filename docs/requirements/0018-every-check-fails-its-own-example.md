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
2. Releases ship the example
   1. GIVEN Developer releases a check
      1. WHEN the release builds
         1. THEN the check's failing example ships beside its programs
