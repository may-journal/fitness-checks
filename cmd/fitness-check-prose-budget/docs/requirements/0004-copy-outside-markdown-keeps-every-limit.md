# 0004 Copy Outside Markdown Keeps Every Limit

## Why

I read copy in any text file whose sentences and paragraphs and sections and lists stay as short as a doc's.

## Measurement

text files outside Markdown whose copy passes every prose limit

-

text files outside Markdown the check judges

## Requirements

1. Copy keeps the sentence and list limits
   1. GIVEN Developer has copy in a `.txt` file
      1. WHEN a line holds a sentence over the sentence limit
         1. THEN it fails naming the file with the line
         2. THEN it names the word count with the limit
      2. WHEN a bullet line holds more words than a list item may
         1. THEN it fails as a list item
      3. WHEN a run of bullet lines holds more items than a list may
         1. THEN it fails naming the line of the first item past the limit
      4. WHEN a long line is a keyword list
         1. THEN it passes as no prose
      5. WHEN the repo lowers the sentence limit in `.fitnessrc.json`
         1. THEN a line past the lower limit fails
2. Copy keeps the paragraph and section limits
   1. GIVEN Developer has paragraphs of copy in a `.txt` file
      1. WHEN lines between blank lines hold more sentences than a paragraph may
         1. THEN it fails naming the line the paragraph starts on
      2. WHEN more paragraphs than a section may follow one heading line
         1. THEN it fails naming the heading with its line
      3. WHEN a lone line with no closing stop heads each few paragraphs
         1. THEN it passes since each heading starts a new section
3. Each value is its own copy
   1. GIVEN Developer has many short values in a JSON file
      1. WHEN the values together pass the section limits
         1. THEN it passes since no value runs into the next
      2. WHEN one value holds more sentences than a paragraph may
         1. THEN it fails at the line of the value
