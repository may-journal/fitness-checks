# 0001 Docs Are Text

## Why

A picture in docs outlives the screen it shows. I want docs I can trust to match the repo.

## Measurement

docs pages whose paths all exist

-

files in docs

## Requirements

1. Docs hold only Markdown
   1. GIVEN Developer has a docs folder
      1. WHEN it holds another kind of file
         1. THEN the check fails naming the file
2. Each path a page names exists
   1. GIVEN Developer has a page in docs or a root README
      1. WHEN a path it names is gone
         1. THEN the check fails naming the line
      2. WHEN each path exists or names no file of the repo
         1. THEN the check passes
3. A repo names its own docs folders
   1. GIVEN Developer lists docs folders in settings
      1. WHEN a listed folder holds a picture
         1. THEN the check fails naming the file
