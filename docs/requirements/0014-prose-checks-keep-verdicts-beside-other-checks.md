# 0014 Prose Checks Keep Verdicts Beside Other Checks

## Why

I get one verdict on a source file with or without other checks running, since a shared view hides no copy.

## Measurement

source files judged the same beside other checks

-

source files the prose checks judge

## Requirements

1. Source files keep their verdict beside other checks
   1. GIVEN Developer runs two prose checks at once so the runner shares each source file's code view
      1. WHEN a file with a source extension holds JSON with a long sentence in a value
         1. THEN it fails at the line of the value
         2. THEN a byte order mark before the JSON changes nothing
      2. WHEN a source file holds a long sentence only in a string of its code
         1. THEN it passes
