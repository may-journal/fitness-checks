# 0004 Each Org Reads Its Own Calls

## Why

My org checks its own pinned calls and the engine's, with no other org named in the check.

## Measurement

repos of another org whose own calls were read

-

repos of another org with pinned calls

## Requirements

1. Reads my org's calls
   1. GIVEN Developer has a repo of another org with pinned calls
      1. WHEN Actions or the GitHub origin names its owner
         1. THEN it reads that org's calls
         2. THEN it reads calls into the engine or checks repo's org
         3. THEN it skips calls into any other org
         4. THEN a bad ref fails at its line
      2. WHEN nothing names its owner
         1. THEN it notes that its own org's calls were not read
