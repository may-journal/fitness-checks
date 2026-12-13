# 0001 READMEs Hold No Copy Of Nearer Docs

## Why

I read each fact once, in the file nearest the code, and a farther README links there.

## Measurement

README sentences that no nearer doc comment or README holds

-

README sentences the check judges

## Requirements

1. A README fails on a copy of a doc comment
   1. GIVEN Developer has a root README paragraph that copies a package doc comment after a linked sentence
      1. WHEN `fitness readme-dedupe` runs
         1. THEN it fails naming each file with its line
2. The farther README fails on a shared sentence
   1. GIVEN Developer has a README sentence also in a README in a folder below
      1. WHEN `fitness readme-dedupe` runs
         1. THEN it fails on the farther README naming the nearer one
3. A link or a code fence or a skip passes
   1. GIVEN Developer has a root README that repeats a package doc comment
      1. WHEN a link or a code fence or a skip with a reason stands in place of the copy
         1. THEN it passes
4. A skip states its reason
   1. GIVEN Developer has a `readmeDedupe.skip` entry with no reason
      1. WHEN `fitness readme-dedupe` runs
         1. THEN it fails naming the entry
5. A README fails on a copy of a requirement doc
   1. GIVEN Developer has a root README sentence that a requirement doc in `docs/requirements` states
      1. WHEN `fitness readme-dedupe` runs
         1. THEN it fails naming the requirement doc with its line
