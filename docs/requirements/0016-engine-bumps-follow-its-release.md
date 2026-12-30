# 0016 Engine Bumps Follow Its Release

## Why

The checks build on each new fitness-runner release as soon as it ships, and nothing here runs on a timer to find it.

## Measurement

fitness-runner releases that open a bump pull request here

-

fitness-runner releases

## Requirements

1. Opens a bump for a newer release
   1. GIVEN Developer has fitness-runner send `fitness-runner-released` for a newer release
      1. WHEN the Engine bump workflow runs
         1. THEN it bumps `go.mod` to that release on its own branch
         2. THEN it opens a pull request that closes the bump issue
         3. THEN no Dependabot config runs on a timer
         4. THEN it closes each older bump pull request
2. Stays quiet for an older release
   1. GIVEN Developer has a dispatch for a prerelease or a release no newer than `go.mod` holds
      1. WHEN the Engine bump workflow runs
         1. THEN it opens no pull request
3. Finishes a bump a failed run left
   1. GIVEN Developer has the bump branch a failed run left with no pull request
      1. WHEN the Engine bump workflow runs again
         1. THEN it makes the branch again
         2. THEN it opens the pull request
4. Writes a changelog entry that is no copy
   1. GIVEN Developer has two bumps to different releases
      1. WHEN both entries are compared
         1. THEN it finds no duplicated line
