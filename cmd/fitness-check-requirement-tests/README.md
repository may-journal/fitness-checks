# requirement-tests

Runs the repo's requirement tests in the tests stage, with the test command the [requirements](../fitness-check-requirements/README.md) config names.

## Behavior

[Requirements](docs/requirements)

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
