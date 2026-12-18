### 2026.12.18.1900

> A change to how data merges or syncs between devices comes with a test for every rule it touches.

- Feat: the new `rule-change-has-tests` check finds each function a branch changes in a merge or sync rule file.
- Feat: a changed rule fails unless a line the branch adds to a test file names it.
- Feat: rule files default to sources named for merging, syncing, conflicts, reconciling or replicas; `ruleChangeHasTests.files` replaces that.
- Test: requirement 0001 of `rule-change-has-tests` changes Go and Swift rules on a branch off main, with and without a test.
