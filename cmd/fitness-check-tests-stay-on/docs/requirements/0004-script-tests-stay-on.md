# 0004 Script Tests Stay On

## Why

A test run passes when its tests were left out. I want to know that each script test I wrote still runs.

## Measurement

script tests that run

-

script tests in the repo

## Requirements

1. A script test that cannot fail is found
   1. GIVEN Developer has a script test
      1. WHEN it is switched off or runs alone
         1. THEN the check fails naming its line
      2. WHEN it is commented out
         1. THEN the check says so
2. A script test that runs passes
   1. GIVEN Developer has a script test
      1. WHEN the same words are in a string or a file without tests
         1. THEN the check passes
