# 0013 Prose Checks Judge Every Text File

## Why

I get the copy in any tracked file judged, since the prose checks tell text by its content and never by its extension.

## Measurement

tracked text files the prose checks judge

-

tracked text files a person wrote

## Requirements

1. Text is told by its content
   1. GIVEN Developer has a repo with a long sentence in files of many kinds
      1. WHEN the sentence sits in a file with an unknown extension or with none
         1. THEN a prose check fails naming the file with its line
      2. WHEN the file also holds a NUL byte or bytes that are not UTF-8
         1. THEN it passes as no text
      3. WHEN most lines of the file read as code or data though it opens like markup
         1. THEN it passes since no parser reads that file
2. Copied files are left out
   1. GIVEN Developer has a long sentence in a file nobody in the repo wrote
      1. WHEN the file is a lockfile or a license under any common name or sits in a vendored folder
         1. THEN it passes
      2. WHEN `.gitattributes` marks the file `linguist-generated`
         1. THEN it passes too
3. Parsers find the copy in a format
   1. GIVEN Developer has a long sentence inside a file with structure
      1. WHEN a JSON or YAML value or a string catalog value or a `.strings` value holds it
         1. THEN it fails at the line of the value
         2. THEN a key or a catalog comment of that length passes
         3. THEN a UTF-16 `.strings` file is read the same
         4. THEN an entry after a line or block comment in a `.strings` file still fails
      2. WHEN an HTML paragraph holds it across inline tags
         1. THEN it fails at the line the paragraph starts on
         2. THEN text in a script or a style or a code element passes
         3. THEN a heading element starts a section that counts its paragraphs
      3. WHEN a cell of a delimited file holds it
         1. THEN it fails at the line of the cell
