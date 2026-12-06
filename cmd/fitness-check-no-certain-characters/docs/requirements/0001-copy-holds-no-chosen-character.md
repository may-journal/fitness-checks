# 0001 Copy Holds No Chosen Character

## Why

I read copy free of the characters my repo bans, so a dashed line never ships in a store listing or a screenshot.

## Measurement

lines of copy with no chosen character

-

lines of copy the check judges

## Requirements

1. Chosen characters fail
   1. GIVEN Developer chose the em dash plus the en dash plus the hyphen
      1. WHEN a line holds a chosen dash or a look-alike or its entity
         1. THEN it fails naming the file with the line
         2. THEN it names the character plus the fix
         3. THEN it quotes the copy around it
      2. WHEN a spaced hyphen or a double hyphen stands between two words
         1. THEN it fails as a hyphen used as a dash
      3. WHEN one sits in fastlane metadata or a screenshots JSON or a string catalog or a `.strings` file or a site page
         1. THEN it fails in each file
      4. WHEN a string literal in source code holds one
         1. THEN it fails naming the line
         2. THEN it fails beside another check too
2. Other hyphens pass
   1. GIVEN Developer has copy whose hyphens are no dash
      1. WHEN a hyphen with no space sits in a compound or a date or a number range or a locale code
         1. THEN it passes
      2. WHEN a dash sits in code or a CLI flag or a URL or front matter or a rule
         1. THEN that line passes
      3. WHEN a string catalog key or a catalog comment or a code comment or a test holds one
         1. THEN none is judged
      4. WHEN code or a command in a parsed value spaces a hyphen
         1. THEN it passes as a minus or an option
3. The repo chooses the characters
   1. GIVEN Developer has copy with an em dash plus an en dash plus a hyphen used as a dash plus a bullet
      1. WHEN `.fitnessrc.json` lists none
         1. THEN only the em dash fails
      2. WHEN it lists the en dash plus the hyphen plus the bullet
         1. THEN those fail while the em dash passes
      3. WHEN an entry is no single character or code point
         1. THEN the run fails naming it
