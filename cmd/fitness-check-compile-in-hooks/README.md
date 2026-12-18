# compile-in-hooks

Builds the repo in the git hooks, so a broken build, Release build or workflow file never leaves the machine ([#349](https://github.com/may-journal/fitness-checks/issues/349)).

## Behavior

[Requirement 0001](docs/requirements/0001-hooks-build-the-code-before-it-leaves-the-machine.md)

## Example

```
fitness compile-in-hooks
```

```json
{ "compile": { "debug": "go build ./...", "release": "true" } }
```
