# go-vet

Runs `go vet ./...` in every Go module of the repo, catching suspicious code the compiler accepts. It is on by default.

## Behavior

[Requirement 0001](docs/requirements/0001-go-code-passes-vet.md)

## Unchanged repos

A repo that passed is not vetted again until something `go vet` reads has changed. The check remembers a pass under a hash of the files git sees, reading only a modified or untracked file. Of the ignored files, it reads those beside a Go file, those embedded as `go list` names them, and each testdata folder. It also covers what `go env` answers in each module, the environment, the program and its arguments.

Only a pass is remembered, and only when no file changed while `go vet` ran. Some runs always run `go vet`: with `CI` set, with `-count` in `GOFLAGS`, or with more than 20000 changed files to read. So does a repo outside git, or one that builds from outside itself through a `replace`, a workspace, a link or `-overlay`. `CI=1 fitness go-vet` judges the repo whatever is remembered.

An untracked file of 1 MiB or more that is no Go file counts by its size and write time. The check sees no change outside the repo, such as a newer tool, nor an ignored file a test reads outside testdata. The passes live in `passed-runs` under the runner's cache folder, and one unused for 30 days is deleted.

## Example

```
fitness go-vet
```

It reads no `.fitnessrc.json` key.

