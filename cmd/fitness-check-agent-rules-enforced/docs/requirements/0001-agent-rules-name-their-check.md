# 0001 Agent Rules Name Their Check

## Why

I add an agent rule only with the check that enforces it, or the open Plan that will add one. No rule then lives as prose alone.

## Measurement

changed agent rule lines that name a registered check or an open Plan

-

changed agent rule lines

## Requirements

1. New rules name their check
   1. GIVEN Developer has a repo with agent Markdown
   2. GIVEN GitHub answers for the check index in its index.json format
   3. GIVEN GitHub answers for each Plan
      1. WHEN a change adds a rule line with no tag
         1. THEN it fails naming the line
         2. THEN it names the next step
      2. WHEN a new rule carries a tag for a registered check or an open Plan
         1. THEN it passes
      3. WHEN a tag names an unknown check or a closed Plan or a missing Plan
         1. THEN it fails naming the tag
2. Edits to old rules pass
   1. GIVEN Developer has agent Markdown holding rules with no tag
      1. WHEN a change fixes a typo in a rule or deletes one
         1. THEN it passes
      2. WHEN a new line states no rule or quotes a tag in code
         1. THEN that line needs no tag
      3. WHEN a repo adds a glob in `agentRulesEnforced.files` or names agent Markdown in another case
         1. THEN a rule added there fails without a tag
         2. THEN an agent file in a test folder is not judged
      4. WHEN a change drops the tag of a tagged rule
         1. THEN it fails naming the line
3. A full scan judges every tag
   1. GIVEN Developer has agent Markdown whose tag links a closed Plan
      1. WHEN the run scans the whole repo
         1. THEN the tag of the closed Plan fails
         2. THEN a symlink to that file adds no second finding
      2. WHEN GitHub cannot answer or the Plan sits in a repo the token cannot read
         1. THEN it passes with a note
