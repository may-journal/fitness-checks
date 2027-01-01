# 0001 A Release File Shows Only Tested Features

## Why

I tell people only what a test proves, so no claim outlives its test.

## Measurement

features in release files whose test names their moment

-

features in release files

## Requirements

1. A feature has a tested requirement
   1. GIVEN Developer has a file in `marketing/releases` that shows a feature
      1. WHEN its requirement is missing or removed or has no Swift test
         1. THEN the check fails naming the requirement with its line
2. Its test names its moment
   1. GIVEN Developer has a feature with a tested requirement
      1. WHEN the test never names the moment
         1. THEN the check fails naming the moment with its line
      2. WHEN it names the moment as text or as an enum case
         1. THEN the check passes
      3. WHEN it names moments through a variable or a helper
         1. THEN the check passes with a note that only a capture can tell
3. A release file holds only the keys it defines
   1. GIVEN Developer has a release file
      1. WHEN a key is none of its own
         1. THEN the check fails naming the key with the ones it may hold
      2. WHEN it is no JSON or has no list of features
         1. THEN the check fails naming the line
4. A use case names its parts
   1. GIVEN Developer has a `Parts:` line or comment under the Why of a requirement doc
      1. WHEN it holds a number that no doc has
         1. THEN the check fails naming the number
      2. WHEN every number is that of a doc
         1. THEN the check passes
5. A repo with nothing to judge passes
   1. GIVEN Developer has a repo with requirement docs
      1. WHEN it has no release file
         1. THEN it passes with no file judged
      2. WHEN it has no Swift file
         1. THEN the suite skips the check
