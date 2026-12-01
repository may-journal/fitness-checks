# 0001 Changelog Bullets Are Few, Short And Typed

## Why

I read each change's entry at a glance: a few short bullets, each naming its type.

## Measurement

entry files whose sections pass every bullet rule

-

entry files

## Requirements

1. Entry sections stay short and typed
   1. GIVEN Developer has a repo
   2. GIVEN it may hold `changelog/` entry files
      1. WHEN each section holds 3 to 5 bullets under 365 characters each opening with a semantic type
         1. THEN it passes counting the entry files
         2. THEN types read `Feat:` or `feat(scope)!:` alike
      2. WHEN a section or bullet is outside its limits
         1. THEN it fails naming the file
         2. THEN it fails naming the section count for fewer than 3 or more than 5 `- ` bullets
         3. THEN a bullet of 365 characters with its continuation lines joined fails naming its line
         4. THEN it fails naming the bullet's length
      3. WHEN a bullet opens with none of the types `Feat:` through `Revert:`
         1. THEN it fails that bullet alone naming its line
         2. THEN a commit subject of such a type passes
      4. WHEN several entry files break these rules
         1. THEN each error names its own file
      5. WHEN the repo has only a `CHANGELOG.md`
         1. THEN it passes with no files
2. Entry file bullets need to be readable
   1. GIVEN Developer has an entry file that cannot be read
      1. WHEN `changelog-bullets` runs
         1. THEN it reports info instead of failing
