# 0001 READMEs Hold No Copy Of Nearer Docs

## Why

I read each fact once, in the Go doc comments on its code, and a README only links there.

## Measurement

READMEs that hold only a title, a summary, links and the sections a check needs

-

READMEs the check judges

## Requirements

1. A README fails on a copy of a doc comment
   1. GIVEN Developer has a README summary a package doc comment states
      1. WHEN `fitness readme-dedupe` runs
         1. THEN it fails naming each file with its line
2. The farther README fails on a shared sentence
   1. GIVEN Developer has a README summary a README below it states
      1. WHEN `fitness readme-dedupe` runs
         1. THEN the farther README fails naming the nearer one
3. A README of links passes
   1. GIVEN Developer has a README with a title over a one-sentence summary
   2. GIVEN the rest is links plus Example code
   3. GIVEN a skip with a reason names one more section
   4. GIVEN front matter or an HTML comment sits in it
      1. WHEN `fitness readme-dedupe` runs
         1. THEN it passes
4. A skip states its reason
   1. GIVEN Developer has a `readmeDedupe.skip` entry with no reason
      1. WHEN `fitness readme-dedupe` runs
         1. THEN it fails naming the entry
5. A README fails on a copy of a requirement doc
   1. GIVEN Developer has a README summary a requirement doc states
      1. WHEN `fitness readme-dedupe` runs
         1. THEN it fails naming the requirement doc with its line
6. Other text fails
   1. GIVEN Developer has a README
      1. WHEN it holds a paragraph or a table
         1. THEN it fails naming each line
      2. WHEN it holds a heading the config does not name
         1. THEN it fails naming the heading line
         2. THEN it names the code docs as the home
      3. WHEN it holds code outside a named section
         1. THEN it fails naming the opening fence line
7. The summary is one sentence
   1. GIVEN Developer has a README summary of two sentences
      1. WHEN `fitness readme-dedupe` runs
         1. THEN it fails naming the summary line
8. The fix trims a README to its links
   1. GIVEN Developer has a README that fails its shape
      1. WHEN `fitness readme-dedupe --fix` runs
         1. THEN it deletes each failing line
         2. THEN it cuts the summary to its first sentence
         3. THEN the README passes
