# 0019 House Style Checks Run Apart

## Why

An adopter runs the universal checks alone, and this org keeps its house style checks. A check that judges this org's own conventions declares the house profile, and every other check stays universal.

## Measurement

house style checks a universal run skips

-

house style checks

## Requirements

1. A universal run skips the house style checks
   1. GIVEN Developer sets `profiles` to `universal`
      1. WHEN the suite runs in a repo with nothing to judge
         1. THEN each house style check shows as skipped
         2. THEN each universal check still runs
2. A check's README names its profile
   1. GIVEN AI agent reads a check's README
      1. WHEN its Profile section links the house profile
         1. THEN `--describe` names the house profile
      2. WHEN it has no Profile section
         1. THEN `--describe` names no profile
      3. WHEN its Profile link names no profile
         1. THEN `--describe` fails naming the link
