# 0002 Verified Calls Are Remembered

## Why

I wait on GitHub only for a workflow call it has not verified lately. A commit then gets its answer at once.

## Measurement

pinned workflow calls answered with no read of GitHub

-

pinned workflow calls an earlier run verified

## Requirements

1. Verified calls are remembered
   1. GIVEN Developer has pinned calls that an earlier run verified
      1. WHEN the same calls run again within a day
         1. THEN it passes
         2. THEN it reads GitHub for none of them
      2. WHEN a tag call was verified more than a day ago
         1. THEN it reads the tag again
         2. THEN it reads the path at the tag again
      3. WHEN a call pinned to a full sha was verified years ago
         1. THEN it reads nothing for the sha call
      4. WHEN the run is in CI
         1. THEN it trusts no remembered tag call
         2. THEN it still trusts a remembered sha call
      5. WHEN the earlier run failed a call
         1. THEN it asks GitHub about that call anew
         2. THEN it fails that call as before
      6. WHEN many workflow files hold the same call
         1. THEN it reads GitHub once for that call
