# Check folders

Each folder here is one check program, and each ships `testdata/failing.txtar`, a small repo the check fails.

## Failing example

- The archive is [txtar](https://pkg.go.dev/golang.org/x/tools/txtar): a comment, then a `-- path --` line before each file of a whole repo.
- The full suite run on that repo fails this check alone, with two or more findings, as requirement [0018](../docs/requirements/0018-every-check-fails-its-own-example.md) proves.
- An optional `.fitness-example.json` file sets earlier commits, the commit message, an `origin/main` base, staged files, a blob to pipe, arguments for a check run alone, the environment and stand-in programs. The `Manifest` type in [failing.go](../internal/acceptance/failing.go) documents each field.
- Go code sits under `test/` beside a `go.mod` and one requirement doc, so the repo needs no architecture views.
- A check that stops at its first finding shows one, and a check no repo can fail offline says why in the test instead of shipping an example.
- Each release publishes the archive beside the programs as `<tag>.failing.txtar`.

## Example

```sh
REQUIREMENT_SHARD=1/1 sh tests/requirements.sh -run 'Test0018_1/0018.1.._gofmt'
```
