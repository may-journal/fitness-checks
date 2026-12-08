# 0001 Text Files Stay On The Allowlist

## Why

I find the architecture and the requirements in one place each. Rules live in checks and notes in issues, so no Markdown file of rules or notes piles up in the repo.

## Measurement

Markdown and text files a check owns or the repo lists

-

Markdown and text files

## Requirements

1. Files no check owns fail
   1. GIVEN Developer has a repo
      1. WHEN a Markdown or `.mdx` or `.txt` file of any case is one no check owns
         1. THEN it fails naming the path
         2. THEN it says why the rule exists
         3. THEN it names the check whose page should hold its facts
      2. WHEN an extra page sits beside the numbered architecture pages or a README sits in a test folder
         1. THEN the extra file fails
      3. WHEN a file is a numbered architecture page or requirement doc or changelog entry or README or template or `version.txt`
         1. THEN the owned file passes
      4. WHEN a Go comment embeds a file or git does not track it or marks it `linguist-generated`
         1. THEN that file passes too
         2. THEN a `_` or `.` name below a folder it embeds without `all:` still fails
2. A repo lists exact paths
   1. GIVEN Developer has a repo with `.fitnessrc.json`
      1. WHEN `markdownAllowlist.allow` lists a file's exact path
         1. THEN the listed file passes
      2. WHEN an entry is a glob
         1. THEN it fails naming the entry
3. A branch answers for the files it changes
   1. GIVEN Developer has a branch off main where main holds a file no check owns
      1. WHEN the branch leaves that file untouched
         1. THEN the check passes
      2. WHEN the run scans the whole repo or the branch changes `.fitnessrc.json` or `.gitattributes` or `.gitignore` or a Go file
         1. THEN that file fails
      3. WHEN the branch adds another file no check owns
         1. THEN the added file fails alone
