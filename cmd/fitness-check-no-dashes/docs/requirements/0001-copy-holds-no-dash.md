# 0001 Copy Holds No Dash

## Why

I read copy with no dash in it, so a dashed line never ships in a store listing or a screenshot.

## Measurement

lines of copy with no dash

-

lines of copy the check judges

## Requirements

1. Dashes fail
   1. GIVEN Developer has copy in tracked text files and chose the em dash, the en dash and the hyphen
      1. WHEN a line holds an em dash or an en dash or a look-alike or the entity of one
         1. THEN it fails naming the file with the line
         2. THEN it names the dash plus what to write instead
         3. THEN it quotes the copy around the dash
      2. WHEN two words stand around a hyphen with spaces or around a double hyphen
         1. THEN it fails as a hyphen used as a dash
      3. WHEN the dash sits in fastlane metadata or a screenshots JSON or a string catalog or a `.strings` file or a site page
         1. THEN it fails in each file
      4. WHEN a string literal in source code holds an em dash or an en dash
         1. THEN it fails naming the line
2. Other hyphens pass
   1. GIVEN Developer has copy whose hyphens are no dash
      1. WHEN a hyphen has no space around it in a compound or a date or a number range or a locale code
         1. THEN it passes
      2. WHEN a dash sits in code or a CLI flag or a URL or front matter or a rule
         1. THEN no finding names that line
      3. WHEN a string catalog key or a catalog comment or a code comment or a test holds a dash
         1. THEN no key or comment or test is judged
      4. WHEN source code or a command in a parsed value sets a hyphen between spaces
         1. THEN it passes since it may be a minus sign or an option
3. The repo chooses the characters
   1. GIVEN Developer has copy with an em dash, an en dash and a hyphen used as a dash
      1. WHEN `.fitnessrc.json` lists no characters
         1. THEN only the em dash fails
      2. WHEN `.fitnessrc.json` lists the en dash and the hyphen and a bullet
         1. THEN each of them fails and the em dash passes
         2. THEN a hyphen with no space around it still passes
      3. WHEN an entry is neither one character nor a code point
         1. THEN the run fails naming the entry
