# Check folders

Each folder here is one check program. Each also ships `testdata/failing.txtar`, a small [txtar](https://pkg.go.dev/golang.org/x/tools/txtar) repo that the suite fails on that check alone. The `Manifest` type in [failing.go](../internal/acceptance/failing.go) says how an archive sets its commits, staged files, blob, arguments and stand-ins.

## Behavior

[Requirement 0018](../docs/requirements/0018-every-check-fails-its-own-example.md)

## Example

```sh
REQUIREMENT_SHARD=1/1 sh tests/requirements.sh -run 'Test0018_1/0018.1.1_each_check_alone_fails_its_example_twice_or_more/gofmt'
```
