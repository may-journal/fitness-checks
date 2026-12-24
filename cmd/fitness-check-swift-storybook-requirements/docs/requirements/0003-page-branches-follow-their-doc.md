# 0003 Page Branches Follow Their Doc

## Why

I trust that a page shows each WHEN beside its own words, also after the doc changes.

## Measurement

branches and nested pages that show the WHEN their ID names

-

branches and nested pages

## Requirements

1. Branch IDs match the doc
   1. GIVEN Developer has a page that draws `StorybookBranches` from the docs
      1. WHEN it gives a `StorybookBranch` for each WHEN
         1. THEN it passes
         2. THEN a call that passes `requirements:` is left out since it shows other words
      2. WHEN it leaves out a WHEN
         1. THEN it fails naming the line of the call
         2. THEN it names the branch to add
      3. WHEN a branch or its page has an ID that the doc or the page's acceptance lacks
         1. THEN it fails naming the line of the ID
      4. WHEN an ID is no plain literal
         1. THEN it fails asking for one
2. A renumbered WHEN takes its page along
   1. GIVEN Developer has a page of branches or nested pages in the last commit or the base branch
      1. WHEN a WHEN takes another number while its page stays the same
         1. THEN it fails naming the page
         2. THEN it names the WHEN with its new number
      2. WHEN the pages take the new numbers too
         1. THEN they pass
      3. WHEN only the words of a WHEN change
         1. THEN its page passes under the same number
      4. WHEN git finds no commit the pull request shares with its base
         1. THEN a note says the numbers were not compared
