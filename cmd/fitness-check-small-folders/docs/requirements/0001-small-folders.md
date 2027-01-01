# 0001 Small Folders

## Why

Nothing in a long folder says which files belong together. I want a folder for each feature.

## Measurement

source folders with 20 files or fewer of each language

-

source folders

## Requirements

1. A long source folder fails
   1. GIVEN Developer has a repo in any language
      1. WHEN a source folder holds 21 files of one language side by side
         1. THEN the check fails naming the folder
2. Other folders pass
   1. GIVEN Developer has a repo in any language
      1. WHEN a source folder holds 20 or a test folder holds more
         1. THEN the check passes
3. A repo names its own source folders
   1. GIVEN Developer lists source folders in settings
      1. WHEN every folder holds 21 files
         1. THEN only the listed folder fails
4. A repo sets its own limit
   1. GIVEN Developer sets the most files a folder may hold
      1. WHEN a source folder holds one more
         1. THEN the check fails naming that limit
