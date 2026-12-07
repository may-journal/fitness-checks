# go-test

Runs `go test -count=1 ./...` in every Go module of the repo and reports the failing tests, so every run runs every test. It is on by default.

## Behavior

[Requirement 0001](docs/requirements/0001-go-tests-pass.md)

## Example

```
fitness go-test
```

It reads no `.fitnessrc.json` key.

