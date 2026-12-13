# pr-closes-issue

Validates that a pull request description closes at least one issue on merge.

## Behavior

[Requirement 0001](docs/requirements/0001-a-pr-closes-its-issue.md)

## Example

```
fitness pr-closes-issue
fitness pr-closes-issue --body "text"
fitness pr-closes-issue --body-file body.md --emit-closed
fitness pr-closes-issue --body-file body.md --require-close 12
```
