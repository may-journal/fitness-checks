# Contributing

Thank you for helping. This page says how to build and test the checks, and how to propose a new check or a fix.

## Build and test

You need Go, at the version `go.mod` names, and the fitness installer from [fitness-runner](https://github.com/may-journal/fitness-runner).

- `scripts/test-check.sh <name>` builds one check, vets and tests it, and prints its `--describe` answer.
- `tests/requirements.sh` runs the requirement tests the way a user meets the checks.
- `go test ./...` runs every unit test.

Turn on the hooks once in your clone, so each commit and push runs the suite:

```sh
git config --local core.hooksPath .fitness-hooks
```

## Propose a change

Every pull request closes one approved issue, and the hooks and the pull request checks hold it to that.

1. Open an issue from a template: a Bug for something broken, or an Idea for a new check.
2. A maintainer turns an Idea into a Plan, and approves the Plan or the Bug in a comment.
3. Open a pull request that closes it, filled in from the pull request template.

A new check lives in `cmd/fitness-check-<name>`. Copy the shape of an existing one: a `doc.go` that states the rule, a `README.md`, and requirement tests in its own `requirements` folder. Add its folder to `packages` in `.fitnessrc.json`.

Each pull request adds one entry file under `changelog`, named for the time and the change.

## Conduct and security

Everyone here follows the [code of conduct](CODE_OF_CONDUCT.md). Report a security flaw in private, as the [security policy](SECURITY.md) says.
