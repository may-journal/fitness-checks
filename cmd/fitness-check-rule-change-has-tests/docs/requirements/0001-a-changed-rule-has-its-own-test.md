# 0001 A Changed Rule Has Its Own Test

## Why

I test every merge or sync rule a change touches. A rename on one device never duplicates an item on another.

## Measurement

changed merge and sync rules that a changed test calls

-

changed merge and sync rules

## Requirements

1. A changed rule needs a test that names it
   1. GIVEN Developer has a branch that changes a function in a sync file
      1. WHEN no test the branch changes names the function
         1. THEN the check fails naming the rule where it opens
      2. WHEN a test the branch adds calls the function
         1. THEN the check passes
2. Rule files are found by name
   1. GIVEN Developer changes a function while setting no rule files
      1. WHEN its file is named for merging
         1. THEN the check judges it
      2. WHEN its file has another name
         1. THEN the check passes
      3. WHEN a rule word only ends another word in its name
         1. THEN the check passes too
3. A repo lists its own rule files
   1. GIVEN Developer sets `ruleChangeHasTests.files`
      1. WHEN the branch changes a function in a listed file
         1. THEN the check judges it
4. Only the changed rules need tests
   1. GIVEN Developer has a rule file with two rules
      1. WHEN the branch changes one of them
         1. THEN the check names only that one
5. The commit hook judges what the commit stages
   1. GIVEN Developer has committed a rule change on a branch
      1. WHEN the commit stages a test that calls the rule
         1. THEN the check passes
6. Only code inside a rule counts
   1. GIVEN Developer has a rule file
      1. WHEN the branch changes only a line between its rules
         1. THEN the check passes
7. An empty list judges no file
   1. GIVEN Developer sets `ruleChangeHasTests.files` to an empty list
      1. WHEN the branch changes a function in a sync file
         1. THEN the check passes
