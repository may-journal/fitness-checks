# pr-closes-issue

Validates that a pull request description closes at least one issue on merge ([#69](https://github.com/may-journal/fitness-runner/issues/69)).

## Behavior

[Requirement 0001](docs/requirements/0001-a-pr-closes-its-issue.md)

## Profile

[House](../../docs/requirements/0019-house-style-checks-run-apart.md)

## Example

```
fitness pr-closes-issue
fitness pr-closes-issue --body "text"
fitness pr-closes-issue --body-file body.md --emit-closed
fitness pr-closes-issue --body-file body.md --require-close 12
```
