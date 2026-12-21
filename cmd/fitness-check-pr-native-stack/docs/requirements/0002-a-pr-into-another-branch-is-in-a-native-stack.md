# 0002 A PR Into Another Branch Is In a Native Stack

## Why

I trust that a PR into another PR's branch merges in order, because GitHub holds both in one stack.

## Measurement

PRs into a branch other than the default that sit in a native stack

-

PRs into a branch other than the default

## Requirements

1. A base other than the default branch needs a native stack
   1. GIVEN Developer has a PR whose text says nothing of stacks
      1. WHEN its base is not the default branch while no native stack holds it
         1. THEN it fails naming both branches
         2. THEN it names `gh stack link` as the fix
      2. WHEN a native stack holds it or its base is the default branch of any name
         1. THEN it passes
      3. WHEN a rerun event carries a base that GitHub has since changed
         1. THEN the base GitHub gives now counts
2. An unread base fails
   1. GIVEN Developer has a PR to look up
      1. WHEN GitHub errors on the PR
         1. THEN it fails saying it could not read the base branch
