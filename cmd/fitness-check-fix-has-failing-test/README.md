# fix-has-failing-test

Fails a `fix` pull request until a test it changes, in a language [requirements](../fitness-check-requirements/README.md) reads, fails only on the base commit ([#350](https://github.com/may-journal/fitness-checks/issues/350)).

## Behavior

[Requirement 0001](docs/requirements/0001-a-fix-has-a-failing-test.md)

## Profile

[House](../../docs/requirements/0019-house-style-checks-run-apart.md)

## Example

```
fitness fix-has-failing-test --pr may-journal/app#12
```
