# 0001 Text Files Stay On The Allowlist

## Why

I find the architecture and the requirements in one place each. Rules live in checks and notes in issues, so no Markdown file of rules or notes piles up in the repo.

## Measurement

Markdown and text files on the allowlist

-

Markdown and text files

## Requirements

1. Files outside the allowlist fail
   1. GIVEN Developer has a repo
      1. WHEN a Markdown or `.mdx` or `.txt` file of any case sits outside the allowlist
         1. THEN it fails naming the path
         2. THEN it says why the rule exists
         3. THEN it names the next step
         4. THEN GitHub gets the annotation on the file with no line
      2. WHEN files sit at a default place in any case or in a package requirement folder
         1. THEN they pass
      3. WHEN a Go comment embeds a file or git does not track it or marks it `linguist-generated`
         1. THEN that file passes too
         2. THEN a `_` or `.` name below a folder it embeds without `all:` still fails
      4. WHEN `AGENTS.md` of any case sits at the root or in a folder
         1. THEN it passes
2. A repo sets its own allowlist
   1. GIVEN Developer has a repo with `.fitnessrc.json`
      1. WHEN `markdownAllowlist.allow` lists globs
         1. THEN they add to the default
         2. THEN each kind of file a check owns still passes
         3. THEN agent instructions pass as owned files even through a symlink
         4. THEN a skill's extra page such as a runbook fails unless `markdownAllowlist.allow` in `.fitnessrc.json` lists it
      2. WHEN a glob does not parse
         1. THEN it fails naming the glob
      3. WHEN globs repeat a default
         1. THEN each fails naming the glob before any file is judged
         2. THEN it says to delete the glob
3. A branch answers for the files it changes
   1. GIVEN Developer has a branch off main where main holds a file outside the allowlist
      1. WHEN the branch leaves that file untouched
         1. THEN the check passes
      2. WHEN the run scans the whole repo or the branch changes `.fitnessrc.json` or `.gitattributes` or `.gitignore` or a Go file
         1. THEN that file fails
      3. WHEN the branch adds another file outside the allowlist
         1. THEN the added file fails alone
