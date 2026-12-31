# requirement-tests

Runs the repo's requirement tests in the tests stage, with the test command the [requirements](../fitness-check-requirements/README.md) config names.

## Behavior

[Requirement 0001](docs/requirements/0001-requirement-tests-run-in-the-tests-stage.md)

## Example

```
fitness requirement-tests
fitness requirement-tests --changed
```

```json
{
  "requirements": {
    "testCommand": "make requirements",
    "testFolders": [
      {"command": "make phone-tests ONLY=\"$TESTS\"", "folders": ["Tests/Both"], "platform": "iOS"},
      {"command": "make mac-tests ONLY=\"$TESTS\"", "folders": ["Tests/Both", "Tests/Mac"], "platform": "macOS"}
    ]
  }
}
```
