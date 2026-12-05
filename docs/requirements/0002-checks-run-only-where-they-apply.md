# 0002 Checks Run Only Where They Apply

## Why

I run every check in any repo with nothing to configure, and each one judges only what it fits. The checks stay fast on big trees, long branches, many docs and large diffs.

## Measurement

Checks that judge only the files they apply to and finish fast at any size

-

Checks

## Requirements

1. Programs declare their files
   1. GIVEN Developer has every check program the repo builds
   2. GIVEN a release is built
      1. WHEN each program declares the files it judges
         1. THEN its patterns compile
         2. THEN its patterns require only known things
         3. THEN it reaches the files it judges in any folder
         4. THEN it reaches no other files such as vendored ones or licenses
2. Empty repos pass
   1. GIVEN Developer has a repo a check cannot judge
   2. GIVEN no checks are chosen
      1. WHEN the installed checks run in that repo
         1. THEN each passes with zero files
         2. THEN each check is listed once in its catalog order
      2. WHEN a check reads an XcodeGen target that lists a resource beside its code
         1. THEN it lists no error for the resource
3. Unreadable inputs are skipped
   1. GIVEN Developer has files a check cannot read
   2. GIVEN it has unreadable history
   3. GIVEN it has a git that cannot answer
      1. WHEN fitness runs that check
         1. THEN it skips them
         2. THEN it names them as info
         3. THEN it judges the rest
4. Removed in 2026.11.26.0000: moved to the read-repo-first check's own requirement
5. Removed in 2026.11.26.0400: moved to the no-fitness-front-matter check's own requirement
6. Large repos stay fast
   1. GIVEN Developer has a large tree with a long branch
   2. GIVEN the tree has hundreds of docs plus changed files
      1. WHEN the repo checks judge it
         1. THEN each gives its verdict with only a few git calls in all
         2. THEN the journey check starts git as often for many package folders as for one
      2. WHEN a Go check judges again a repo it passed with nothing changed
         1. THEN it starts go only to read its settings
7. Removed in 2026.11.26.0400: moved to the requirements and requirements-changed checks' own requirements
8. Bullet docs fail once
   1. GIVEN Developer has a requirement doc in the retired bullet form
      1. WHEN every check runs
         1. THEN exactly one check fails at the doc line
         2. THEN the others pass
