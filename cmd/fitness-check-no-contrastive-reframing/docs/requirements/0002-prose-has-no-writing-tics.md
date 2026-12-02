# 0002 Prose Has No Writing Tics

## Why

I read prose in full sentences that make their point without the stock moves of generated text.

## Measurement

Markdown files and code comments with no writing tic

-

Markdown files and code comment blocks

## Requirements

1. Prose has no writing tics
   1. GIVEN Developer has Markdown prose or code comments
   2. GIVEN some hold a writing tic
      1. WHEN a sentence or heading is a noun phrase with a comma before a trailing modifier
         1. THEN it fails as `postpositive-fragment` quoting the fragment
         2. THEN a heading names its line
      2. WHEN two short sentences open with No before one that opens with Just
         1. THEN it fails as `negation-run`
      3. WHEN a question of three words or fewer is answered by the next sentence
         1. THEN it fails as `self-answered-question`
      4. WHEN a sentence opens with a reveal such as `Here's the thing`
         1. THEN it fails as `here-reveal`
      5. WHEN prose holds a stock phrase such as `delve` or `a testament to`
         1. THEN it fails as `stock-phrase` quoting the phrase
      6. WHEN any subject is `not just` one thing before a comma or dash restates it
         1. THEN it fails as a reframing
      7. WHEN the sentence has a verb or is a list or a date or a greeting or code
         1. THEN it passes
         2. THEN a question of four words or more passes
         3. THEN a run of No sentences with no Just passes
2. Third-party text is skipped
   1. GIVEN Developer has a book or generated code in the repo
      1. WHEN `.gitattributes` marks the file `linguist-vendored` or `linguist-generated`
         1. THEN its tics pass as third-party text
