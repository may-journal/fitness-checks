# 0002 Unchanged Repos Are Not Tested Again

## Why

I get my answer in milliseconds when nothing changed since the tests passed. I never get a pass the tests did not give.

## Measurement

runs on an unchanged repo that start no `go test`

-

runs on an unchanged repo

## Requirements

1. A repo that passed is tested again only after a change
   1. GIVEN Developer ran it at a terminal on a repo with Go modules
      1. WHEN nothing has changed since the tests passed
         1. THEN it passes with the same count
         2. THEN it never runs `go test`
      2. WHEN a file or a Go setting has changed since the tests passed
         1. THEN it runs `go test` again
         2. THEN a change to `go.sum` alone counts
         3. THEN a changed Go setting such as `GOFLAGS` counts
         4. THEN a changed `.go` file or any file the tests read fails naming its test
      3. WHEN the tests failed
         1. THEN the next run fails naming the test again
      4. WHEN `CI` is set
         1. THEN every run runs `go test`
      5. WHEN `GOFLAGS` holds `-count`
         1. THEN no pass is remembered
      6. WHEN a file git ignores has changed since the tests passed
         1. THEN a file in testdata counts
         2. THEN a file the code embeds counts
         3. THEN a file no build reads does not count
