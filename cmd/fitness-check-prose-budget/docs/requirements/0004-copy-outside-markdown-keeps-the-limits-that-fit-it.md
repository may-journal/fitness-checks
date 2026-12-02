# 0004 Copy Outside Markdown Keeps The Limits That Fit It

## Why

I read store copy whose sentences and bullets stay short, though it is laid out as short lines.

## Measurement

lines of copy outside Markdown that pass the sentence and list item limits

-

lines of copy outside Markdown the check judges

## Requirements

1. Copy keeps two limits
   1. GIVEN Developer has App Store copy in a `.txt` file
      1. WHEN a line holds a sentence over the sentence limit
         1. THEN it fails naming the file with the line
         2. THEN it names the word count with the limit
      2. WHEN a bullet line holds more words than a list item may
         1. THEN it fails as a list item
      3. WHEN the copy is many short lines plus many bullets plus many paragraphs
         1. THEN it passes since no section or paragraph or list limit fits it
      4. WHEN a long line is a keyword list
         1. THEN it passes as no prose
      5. WHEN the repo lowers the sentence limit in `.fitnessrc.json`
         1. THEN a line past the lower limit fails
