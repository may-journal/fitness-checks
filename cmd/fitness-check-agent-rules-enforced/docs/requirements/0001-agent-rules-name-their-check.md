# 0001 Agent Rules Name Their Check

## Why

I build the check first, then add the agent rule it enforces. No rule then lives as prose alone, or as a promise of a check.

## Measurement

added agent rules that name a registered check

-

added agent rules

## Requirements

1. New rules name their check
   1. GIVEN Developer has a repo with agent Markdown
   2. GIVEN GitHub answers for the check index in its index.json format
      1. WHEN a change adds an untagged bullet or table row in any wording
         1. THEN it fails naming the line
         2. THEN it says to build the check first
      2. WHEN an untagged step or paragraph holds a directive word
         1. THEN that line fails too
      3. WHEN a new rule carries a tag for a registered check
         1. THEN it passes
      4. WHEN a new line states no rule such as a table header
         1. THEN that line needs no tag
      5. WHEN a tag names an unknown check
         1. THEN it fails naming the tag
      6. WHEN an added or edited line carries a `plan:` tag of an open Plan
         1. THEN it fails since a Plan enforces nothing yet
      7. WHEN the repo's org names its own checks repo in `FITNESS_CHECKS_REPO`
         1. THEN it reads the index of that repo alone
2. Every agent file is judged
   1. GIVEN Developer adds a rule with no tag
      1. WHEN it sits in any Markdown file of a skill folder
         1. THEN it fails naming the file
      2. WHEN a glob in `agentRulesEnforced.files` covers it or its file is named in another case
         1. THEN it fails there too
      3. WHEN its file is renamed from outside agent Markdown
         1. THEN each rule in the file counts as added
      4. WHEN a test folder holds it
         1. THEN it is not judged
3. A full scan judges every check tag
   1. GIVEN Developer has agent Markdown with tags
      1. WHEN a `plan:` tag links a closed Plan
         1. THEN it passes without asking GitHub
      2. WHEN a `check:` tag names an unknown check
         1. THEN it fails naming the tag
         2. THEN a symlink to that file adds no second finding
      3. WHEN GitHub cannot answer
         1. THEN it passes with a note
