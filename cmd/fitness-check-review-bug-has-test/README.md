# review-bug-has-test

Fails a pull request while a bug named in its review has no unit test that fails without the fix ([#350](https://github.com/may-journal/fitness-checks/issues/350)).

## Behavior

[Requirement 0001](docs/requirements/0001-a-review-bug-has-a-failing-test.md)

## Example

```
fitness review-bug-has-test --pr may-journal/app#12
```
