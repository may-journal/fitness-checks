# rule-change-has-tests

Fails a branch that changes a merge or sync rule unless a test it adds or changes names that rule ([#351](https://github.com/may-journal/fitness-checks/issues/351)).

## Behavior

[Requirement 0001](docs/requirements/0001-a-changed-rule-has-its-own-test.md)

## Example

```
fitness rule-change-has-tests
```

```json
{ "ruleChangeHasTests": { "files": ["^Sources/Store/"] } }
```
