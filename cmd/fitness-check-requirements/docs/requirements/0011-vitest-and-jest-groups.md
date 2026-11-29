# 0011 Vitest and Jest Groups

## Why

I keep one describe per requirement doc, so a misnamed group or a table of rows never passes as one owner.

## Measurement

tests that sit in the describe of their own doc

-

tests

## Requirements

1. Tests sit in one describe per doc
   1. GIVEN Developer has a Vitest or Jest repo with requirement docs
      1. WHEN a test sits outside any describe or inside a nested one
         1. THEN it fails naming the describe to put it in
      2. WHEN a describe is not titled with a doc's heading
         1. THEN it fails naming the heading to use
      3. WHEN a second describe repeats a doc's heading
         1. THEN it fails naming the first describe
      4. WHEN a test sits in the describe of another doc
         1. THEN it fails naming the describe of its own doc
      5. WHEN a table test or describe carries an acceptance ID
         1. THEN it fails since its rows repeat the ID
      6. WHEN each test sits in the one describe of its doc
         1. THEN it passes
