# compile-in-hooks

Builds the repo in the git hooks, so a broken build, Release build or workflow file never leaves the machine ([#349](https://github.com/may-journal/fitness-checks/issues/349)).

## Behavior

[Requirements](docs/requirements)

## Example

```
fitness compile-in-hooks
```

```json
{ "compile": { "debug": "cargo check", "release": "cargo build --release", "commitSeconds": 60 } }
```
