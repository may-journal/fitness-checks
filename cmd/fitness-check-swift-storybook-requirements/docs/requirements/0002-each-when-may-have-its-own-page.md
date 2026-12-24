# 0002 Each WHEN May Have Its Own Page

## Why

I open one WHEN of an acceptance on a page of its own, named by its full ID, with none left out.

## Measurement

WHENs with exactly one nested page

-

WHENs of acceptances shown by nested pages

## Requirements

1. Each WHEN may have its own page
   1. GIVEN Developer has a Storybook app whose acceptance holds several WHENs
   2. GIVEN `maxPagesPerAcceptance` is left at 1
      1. WHEN each WHEN has one page named with its ID
         1. THEN it passes
         2. THEN the IDs count WHENs from 1 through every GIVEN
      2. WHEN a page names a WHEN the doc lacks
         1. THEN it fails naming the page
         2. THEN it says how many WHENs the acceptance has
      3. WHEN two pages name one WHEN
         1. THEN it fails naming both places
         2. THEN a raised `maxPagesPerAcceptance` changes nothing
      4. WHEN only some of the WHENs have a page
         1. THEN it fails naming the doc line of each other WHEN
         2. THEN it names the page to add
      5. WHEN an acceptance has its own page beside nested pages
         1. THEN it fails naming a page of each form
      6. WHEN light mode has one WHEN beside another for dark mode
         1. THEN a page for each passes under a label that names no mode
         2. THEN a label saying light or dark fails the `toggle-owned-variants` check since Storybook's header has a switch for that
