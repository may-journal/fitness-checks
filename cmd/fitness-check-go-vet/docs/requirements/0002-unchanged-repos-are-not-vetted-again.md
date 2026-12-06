# 0002 Unchanged Repos Are Not Vetted Again

## Why

I get my answer in milliseconds when nothing changed since the code passed. I never get a pass `go vet` did not give.

## Measurement

runs on an unchanged repo that start no `go vet`

-

runs on an unchanged repo

## Requirements

1. A repo that passed is vetted again only after a change
   1. GIVEN Developer ran it at a terminal on a repo with Go modules
      1. WHEN nothing has changed since every module was clean
         1. THEN it passes with the same count
         2. THEN it never runs `go vet`
      2. WHEN a file go builds from or a Go setting has changed since every module was clean
         1. THEN it runs `go vet` again
         2. THEN a change to `go.sum` alone counts
         3. THEN a changed Go setting such as `GOFLAGS` counts
         4. THEN a changed `.go` file fails naming its finding
      3. WHEN `go vet` found a problem
         1. THEN the next run fails naming the finding again
      4. WHEN `CI` is set
         1. THEN every run runs `go vet`
2. A repo in doubt is vetted
   1. GIVEN Developer ran it at a terminal on a repo whose modules were clean
      1. WHEN a variable of the environment has changed
         1. THEN the new environment gets its own run of `go vet`
      2. WHEN a Go file changed while `go vet` ran
         1. THEN no pass is remembered for the file as it was
      3. WHEN a module replaces another with a folder outside the repo
         1. THEN the repo is vetted on each run
