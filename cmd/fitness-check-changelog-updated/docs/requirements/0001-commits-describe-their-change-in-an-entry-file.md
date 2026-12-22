# 0001 Commits Describe Their Change In An Entry File

## Why

I get each commit's changelog entry checked for being about its change before I commit it.

## Measurement

staged commits whose entry file shares enough words with their diff

-

staged commits

## Requirements

1. Staged changes carry their entry
   1. GIVEN Developer has staged a change in a repo
      1. WHEN the run has no staged change to judge
         1. THEN a mid-merge or mid-cherry-pick or mid-revert run skips
         2. THEN a run with nothing staged skips
         3. THEN one git call finds the replay states
      2. WHEN no entry file is staged
         1. THEN it fails asking for a `changelog/<yyyy-mm-dd-HHMM>-<change>.md` entry file
      3. WHEN the entry shares 3 added words with the rest or each word of a smaller rest
         1. THEN it passes whatever `CHANGELOG.md` holds
      4. WHEN they share fewer words
         1. THEN it counts `CHANGELOG.md` as part of the rest
         2. THEN it fails with the count
         3. THEN an entry heading's stamp matches nothing
      5. WHEN words are short or cased differently or on unchanged lines
         1. THEN only added words of 3 or more letters count
2. A branch adds one entry per commit
   1. GIVEN Developer has a branch with release tags
   2. GIVEN its commits add entry files
      1. WHEN a commit adds an entry file whose name lacks its heading's date
         1. THEN it fails naming the file it should be
      2. WHEN a later commit on the branch adds another entry
         1. THEN it fails naming the branch's entry
         2. THEN it names each new one
      3. WHEN the branch stacks on another `origin` branch
         1. THEN that branch's commits do not count
         2. THEN its first commit adds its entry
      4. WHEN the commit is on the default branch
         1. THEN each commit is judged alone
         2. THEN it may add its own entry
      5. WHEN a commit edits an entry file the newest release tag holds
         1. THEN it fails asking for a new entry file instead
      6. WHEN a commit only drops that entry's front matter
         1. THEN it passes
3. Git answers
   1. GIVEN Developer has a git directory that is unreadable
      1. WHEN it judges a staged change
         1. THEN it reports info instead of failing
