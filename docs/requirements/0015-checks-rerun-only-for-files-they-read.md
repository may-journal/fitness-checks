# 0015 Checks Rerun Only For Files They Read

## Why

I edit a doc and get my verdict in a second, since only the checks that read it start again.

## Measurement

checks started again by an edit to a file they read

-

checks started again by an edit

## Requirements

1. Programs name every file they read
   1. GIVEN Developer has every check program the repo builds
      1. WHEN a file changes that a check never reads
         1. THEN the check's patterns leave that file out
         2. THEN the check requires no whole repo
2. Go checks that run no test keep a pass across a doc edit
   1. GIVEN Developer has a Go module whose package embeds a file
   2. GIVEN a Go check that runs no test passed it
      1. WHEN only a doc changed since the pass
         1. THEN the Go check starts go just for its settings
      2. WHEN the embedded file changed since the pass
         1. THEN the Go check runs go again
3. Script tests keep their pass across a doc edit
   1. GIVEN Developer has the release script tests passing in go test's cache
      1. WHEN a doc changes that no program embeds
         1. THEN the script tests stay cached
      2. WHEN a script or Go file they start changes
         1. THEN go test runs the script tests again
