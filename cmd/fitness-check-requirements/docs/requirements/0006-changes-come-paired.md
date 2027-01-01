# 0006 Changes Come Paired

## Why

I change a requirement test and its doc together, so neither drifts from the other.

## Measurement

changed requirement tests and docs that come with their partner

-

changed requirement tests and docs

## Requirements

1. A test and its doc change together
   1. GIVEN Developer has requirement tests with docs
      1. WHEN a test or a doc changes without its partner
         1. THEN it fails naming both files
      2. WHEN a test is named for two requirements
         1. THEN a change to either doc pairs it
      3. WHEN a shared helper changes
         1. THEN the helper needs no partner
      4. WHEN a merge or a cherry-pick or a revert replays a change
         1. THEN only its own changes are judged
      5. WHEN a commit is amended
         1. THEN it is judged since its parent
      6. WHEN a failing test is fixed
         1. THEN it needs no doc
      7. WHEN only comments or formatting change
         1. THEN the comment or format change needs no partner
         2. THEN a reformat or rename of numbered acceptances needs no partner
2. A doc change outside its acceptances pairs with no test
   1. GIVEN Developer has a changed requirement test with its doc
      1. WHEN the doc changes outside its acceptances
         1. THEN the test still needs a changed acceptance
3. Reading words from the String Catalog needs no doc
   1. GIVEN Developer has a Swift test that types words the String Catalog holds
      1. WHEN the test swaps those words for their reference
         1. THEN the swap needs no doc
      2. WHEN the test changes anything else beside the swap
         1. THEN it still needs its doc
4. Sharing a repeated text needs no doc
   1. GIVEN Developer has Swift tests that type the same text
      1. WHEN a test swaps the text for a constant that holds it
         1. THEN the shared text needs no doc
      2. WHEN the constant holds another text
         1. THEN the test still needs its doc
5. Links need no partner
   1. GIVEN Developer has a linked doc
      1. WHEN only links change
         1. THEN it neither needs nor gives a partner
      2. WHEN words change in text or code
         1. THEN it needs its partner
