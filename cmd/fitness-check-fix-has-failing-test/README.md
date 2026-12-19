# fix-has-failing-test

Fails a `fix` pull request until a Go test it changes fails on the base commit but passes on its head ([#350](https://github.com/may-journal/fitness-checks/issues/350)).

## Behavior

[Requirement 0001](docs/requirements/0001-a-fix-has-a-failing-test.md)

## Example

```
fitness fix-has-failing-test --pr may-journal/app#12
```
