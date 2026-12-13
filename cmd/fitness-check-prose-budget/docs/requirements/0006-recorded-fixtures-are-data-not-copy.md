# 0006 Recorded Fixtures Are Data Not Copy

## Why

I keep a recorded API answer in a test fixture as it came, and judge only the copy I wrote.

## Measurement

fixture files the check skips

-

text files in `tests`, `fixtures` and `__fixtures__` folders

## Requirements

1. A fixture folder is not judged
   1. GIVEN Developer has a recorded JSON answer with a long sentence
      1. WHEN it sits under `tests/replay`
         1. THEN `prose-budget` passes
      2. WHEN it sits under `fixtures` or `__fixtures__`
         1. THEN `prose-budget` passes without it
2. Copy outside a fixture folder is still judged
   1. GIVEN Developer has a JSON copy file with a long sentence
      1. WHEN it sits under `config`
         1. THEN it fails naming the line with the word count
3. The skipped folders are named
   1. GIVEN Developer runs `fitness explain prose-budget`
      1. WHEN the check describes itself
         1. THEN it names the fixture folders it skips
