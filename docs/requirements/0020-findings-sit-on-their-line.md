# 0020 Findings Sit On Their Line

## Why

I read a failing check on the line it found, inline in Files changed. I never search a whole file for it.

## Measurement

findings that name a line or say why none fits

-

findings a check gives

## Requirements

1. Annotations sit on the line a check knows
   1. GIVEN Developer has a pull request whose files break a check
      1. WHEN a README breaks a rule on lines 3 plus 8
         1. THEN GitHub gets one annotation at each line
         2. THEN `fitness view` marks both lines
      2. WHEN a broken diagram or callout table sits in a doc
         1. THEN GitHub gets the annotation at its line
      3. WHEN no line fits because the file itself is out of place or unformatted
         1. THEN GitHub gets the annotation on the file with no line
2. No check hides a line it knows
   1. GIVEN Developer has the Go source of every check plus the packages they share
      1. WHEN a check builds a finding by hand or gives no reason for a whole file or hides `line %d` inside a message
         1. THEN the test fails naming the place
      2. WHEN a message names a second line on purpose
         1. THEN it passes only with a listed reason
