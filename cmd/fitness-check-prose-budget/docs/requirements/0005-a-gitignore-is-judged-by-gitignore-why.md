# 0005 A Gitignore Is Judged By Gitignore Why

## Why

I give every ignore pattern its own comment, however many patterns the file holds, and one check judges them.

## Measurement

`.gitignore` files with a comment above each pattern that pass both checks

-

`.gitignore` files with a comment above each pattern

## Requirements

1. Patterns each under a comment pass at any count
   1. GIVEN Developer has a `.gitignore` with eight patterns that each have a comment
      1. WHEN `prose-budget` runs
         1. THEN it passes
      2. WHEN `gitignore-why` runs
         1. THEN it passes counting the file
2. A pattern with no comment still fails
   1. GIVEN Developer has a `.gitignore` with a pattern that has no comment
      1. WHEN `gitignore-why` runs
         1. THEN it fails naming the pattern
