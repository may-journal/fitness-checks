# 0003 Java Tests Stay On

## Why

A test run passes when its tests were left out. I want to know that each Java test I wrote still runs.

## Measurement

Java tests that run

-

Java tests in the repo

## Requirements

1. A Java test that cannot fail is found
   1. GIVEN Developer has a Java test
      1. WHEN it is switched off or left to an assumption
         1. THEN the check fails naming its line
      2. WHEN it is commented out
         1. THEN the check says so
2. A Java test that runs passes
   1. GIVEN Developer has a Java test
      1. WHEN a string or another library holds the same words
         1. THEN the check passes
