# 0019 The Local Profile Runs Apart

## Why

An adopter runs the universal checks alone, and this org keeps its own. A check that judges this org's own conventions declares the local profile, and every other check stays universal. The local profile differs from the `local` scope in `fitness list`, which marks a check in a repo's own folder.

## Measurement

checks in the local profile that a universal run skips

-

checks in the local profile

## Requirements

1. A universal run skips the local profile
   1. GIVEN Developer sets `profiles` to `universal`
      1. WHEN the suite runs in a repo the universal checks fit
         1. THEN each check in the local profile shows as skipped
         2. THEN no universal check skips for its profile
         3. THEN a universal check that fits the repo passes
2. One list names the checks in the local profile
   1. GIVEN AI agent edits the list of checks in the local profile
      1. WHEN a check answers `--describe`
         1. THEN it names the local profile for the listed checks alone
      2. WHEN a listed check has no folder under `cmd/`
         1. THEN the requirement tests fail naming it
      3. WHEN the list is out of order or repeats a name
         1. THEN the requirement tests fail showing the list
3. A repo that chooses no profile runs both
   1. GIVEN Developer sets no `profiles`
      1. WHEN the suite runs in a repo the checks fit
         1. THEN no check skips for its profile
         2. THEN a check in the local profile that fits the repo passes
4. A universal run leaves this org's file formats alone
   1. GIVEN Developer has a Swift app with a JSON file of their own in `marketing/releases`
      1. WHEN `profiles` names `universal` alone
         1. THEN no check judges that file
      2. WHEN no `profiles` are set
         1. THEN the suite fails naming its first unknown key
