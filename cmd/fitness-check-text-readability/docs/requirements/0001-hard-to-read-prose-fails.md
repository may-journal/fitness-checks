# 0001 Hard To Read Prose Fails

## Why

I can read any doc, code comment or line of copy, because a check fails prose that scores as hard to read.

## Measurement

text files and comment blocks whose prose passes the readability check

-

text files and comment blocks judged

## Requirements

1. Dense documents fail
   1. GIVEN Developer has Markdown files with plain or dense prose
      1. WHEN a file scores in alarm on at least two of the three formulas
         1. THEN it fails naming the file
         2. THEN it names its prose words plus its scores with no dash
         3. THEN it adds the formulas plus the fix
         4. THEN it adds the paths of its bands plus its behavior
      2. WHEN a file is plain or short or in alarm on one formula or dense only in fenced code
         1. THEN it passes
2. Judging follows the repo and the run
   1. GIVEN Developer has a repo with Markdown files
      1. WHEN an issue or a pull request body is passed with `--body-file`
         1. THEN a dense body fails naming the description
      2. WHEN the repo sets lower bands in `.fitnessrc.json`
         1. THEN the files are judged with those bands
      3. WHEN `--report` is passed
         1. THEN it prints every file's word count with its scores
         2. THEN the verdict is unchanged
3. Dense comments fail
   1. GIVEN Developer has a code comment block of 100 prose words or more
      1. WHEN the block scores in alarm
         1. THEN it fails naming the block as `path:line`
      2. WHEN a dense block holds fewer words than that
         1. THEN it passes
4. Dense copy fails in any text file
   1. GIVEN Developer has a text file that is not Markdown with 100 prose words or more
      1. WHEN its lines of copy score in alarm
         1. THEN it fails naming the file
      2. WHEN the dense words sit in JSON keys or in lines that read as data
         1. THEN it passes
