# 0001 Tests Stay On

## Why

A test run passes when its tests were left out. I want to know that each test I wrote still runs.

## Measurement

Swift tests that run

-

Swift tests in the repo

## Requirements

1. A test that cannot fail is found
   1. GIVEN Developer has a Swift test
      1. WHEN it is switched off or commented out
         1. THEN the check fails naming its line
2. A test that runs passes
   1. GIVEN Developer has a Swift test
      1. WHEN it holds a trait or sits near a sample in a doc comment
         1. THEN the check passes
