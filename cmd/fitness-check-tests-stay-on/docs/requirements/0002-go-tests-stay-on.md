# 0002 Go Tests Stay On

## Why

A test run passes when its tests were left out. I want to know that each Go test I wrote still runs.

## Measurement

Go tests that run

-

Go tests in the repo

## Requirements

1. A Go test that cannot fail is found
   1. GIVEN Developer has a Go test
      1. WHEN it is skipped with no condition or no reason
         1. THEN the check fails naming its line
      2. WHEN it is commented out
         1. THEN the check says so
2. A Go test that runs passes
   1. GIVEN Developer has a Go test
      1. WHEN it is skipped for a reason that depends on the machine
         1. THEN the check passes
