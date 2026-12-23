# 0019 The Local Profile Runs Apart

## Why

An adopter runs the universal checks alone, and this org keeps its own. A check that judges this org's own conventions declares the local profile, and every other check stays universal. The local profile differs from the `local` scope in `fitness list`, which marks a check in a repo's own folder.

## Measurement

checks in the local profile that a universal run skips

-

checks in the local profile

## Requirements

1. A universal run skips the local profile
   1. GIVEN Developer sets `profiles` to `universal`
      1. WHEN the suite runs in a repo with nothing to judge
         1. THEN each check in the local profile shows as skipped
         2. THEN no universal check skips for its profile
2. A check's README names its profile
   1. GIVEN AI agent reads a check's README
      1. WHEN its Profile section links the local profile
         1. THEN `--describe` names the local profile
      2. WHEN it has no Profile section
         1. THEN `--describe` names no profile
      3. WHEN its Profile link names no profile
         1. THEN `--describe` fails naming the link
