# 0001 Issue Titles Match Kind Labels

## Why

An issue's title prefix with its kind label agree, so issue-check never skips a Plan I meant to file.

## Measurement

issues whose title prefix matches their kind labels

-

issues with a kind prefix or kind label

## Requirements

1. Fails a title prefix that disagrees with its kind label
   1. GIVEN Developer has an issue whose title prefix disagrees with its kind label
      1. WHEN the check judges its title with its labels
         1. THEN a prefix without its label fails with why plus the next step
         2. THEN a label without its prefix fails with why plus the next step
2. Passes a title that matches its labels
   1. GIVEN Developer has an issue whose title matches its kind labels
      1. WHEN the check judges its title with its labels
         1. THEN it passes whatever case the label uses
         2. THEN a label that names no kind passes
3. Reads prefixes from issue templates
   1. GIVEN Developer has an issue template whose title opens with a bracketed prefix
      1. WHEN the check judges an issue
         1. THEN the prefix names the template's first label
         2. THEN a template whose title has no prefix adds none
4. Reads its settings from `.fitnessrc.json`
   1. GIVEN Developer has `issueKindLabel.prefixes` in `.fitnessrc.json`
      1. WHEN the check judges an issue
         1. THEN a listed prefix names its label
         2. THEN an empty label drops a prefix
