# go-vet

Runs `go vet ./...` in every Go module of the repo, catching suspicious code the compiler accepts. It is on by default.

## Behavior

[Requirement 0001](docs/requirements/0001-go-code-passes-vet.md)

## Unchanged repos

A repo that passed is not vetted again until something `go vet` reads has changed. The check remembers a pass under a hash of every file in the repo, tracked or not. The hash also covers what `go env` answers in each module, such as the Go version, `GOFLAGS`, `GOOS`, `GOARCH`, `CGO_ENABLED` and `GOEXPERIMENT`. It covers the environment, the check program and its arguments too.

Only a pass is remembered, and only when no file changed while `go vet` ran. Some runs always run `go vet`: with `CI` set, with `-count` in `GOFLAGS`, or in a repo of more than 20000 files. So does a repo that builds from outside itself through a `replace`, a workspace, a link or `-overlay`. `CI=1 fitness go-vet` judges the repo whatever is remembered.

A file of 1 MiB or more that is no Go file counts by its size and write time. The check sees no change outside the repo, such as a newer tool on `PATH`, a database or the clock. The passes live in `passed-runs` under the runner's cache folder, and one unused for 30 days is deleted.

## Example

```
fitness go-vet
```

It reads no `.fitnessrc.json` key.

