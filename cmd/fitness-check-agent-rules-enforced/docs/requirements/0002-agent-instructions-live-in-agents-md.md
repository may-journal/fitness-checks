# 0002 Agent Instructions Live In AGENTS.md

## Why

I keep agent instructions in `AGENTS.md` alone, so every agent reads one copy and none drifts in a `CLAUDE.md`.

## Measurement

repos with no `CLAUDE.md`

-

repos

## Requirements

1. A CLAUDE.md fails
   1. GIVEN Developer has a repo with `AGENTS.md`
      1. WHEN a `CLAUDE.md` file sits at any depth
         1. THEN it fails naming the path
         2. THEN it says to move the content into `AGENTS.md`
      2. WHEN `CLAUDE.md` is a symlink to `AGENTS.md`
         1. THEN that path fails too
      3. WHEN a change moves its rules unchanged into `AGENTS.md` while deleting it
         1. THEN it passes
