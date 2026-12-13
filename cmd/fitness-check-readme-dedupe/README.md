# readme-dedupe

Keeps each fact in the file nearest the code, so a README holds only what no nearer file holds.

Run `fitness explain readme-dedupe` for its keys and their defaults.

## Behavior

[Requirement 0001](docs/requirements/0001-readmes-hold-no-copy-of-nearer-docs.md)

## Example

```
fitness readme-dedupe
```

```json
{
  "readmeDedupe": {
    "skip": []
  }
}
```

```json
{
  "readmeDedupe": {
    "skip": [{ "path": "docs/legacy/README.md", "reason": "frozen copy of the 2025 guide" }]
  }
}
```
