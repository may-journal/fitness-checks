# 0023 Checks Find A Repo's Own Source

## Why

A check of my source works in any language, and leaves out tests and code I copied. I can also name my own folders once.

## Measurement

source checks that read the `sourceFolders` setting

-

source checks

## Requirements

1. Source is found in any language
   1. GIVEN Developer has a repo with no setting
      1. WHEN a check asks for its source files
         1. THEN it gets code in every language the checks know
         2. THEN it gets no test
         3. THEN it gets no copied code
2. A setting narrows the folders
   1. GIVEN Developer lists folders in `sourceFolders`
      1. WHEN a check asks for its source files
         1. THEN it gets only the files in those folders
