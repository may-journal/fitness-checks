# 0170 One Check's Fix Passes The Others

## Why

I make the edit a check asks for, and no other check turns it down.

## Measurement

edits a check asks for that every other check passes

-

edits a check asks for

## Requirements

1. A test that reads its words from the String Catalog passes
   1. GIVEN Developer has a Swift test that fails for typing words the catalog holds
      1. WHEN Developer swaps the words for the reference the failure names
         1. THEN the test passes
         2. THEN no check asks for a doc change
