# duplicate-code

Fails a repo whose duplicated lines pass 1% of its scanned lines.

## Behavior

[Requirement 0001](docs/requirements/0001-duplicate-code-stays-under-one-percent.md)

## Example

```
fitness duplicate-code
```

```json
{
  "duplicateCode": {
    "packageJsonProperties": ["exports", "publishConfig"]
  }
}
```
