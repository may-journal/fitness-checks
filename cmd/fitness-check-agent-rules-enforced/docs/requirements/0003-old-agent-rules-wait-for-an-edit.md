# 0003 Old Agent Rules Wait For An Edit

## Why

I keep old rules with no tag until someone edits them, so no new clause hides in an old line.

## Measurement

edited agent rules that name a registered check

-

edited agent rules

## Requirements

1. An edited rule names its check
   1. GIVEN Developer has agent Markdown holding rules with no tag
      1. WHEN a change edits one letter of a bullet or one clause of a long table row
         1. THEN it fails until the line names a check
      2. WHEN only spacing changes or a line moves or goes
         1. THEN it passes
      3. WHEN a moved line lands twice
         1. THEN the second copy fails
2. A tagged rule keeps its tag
   1. GIVEN Developer has a rule tagged with its check
      1. WHEN a change drops the tag
         1. THEN it fails naming the line
