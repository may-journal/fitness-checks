# comment-structure

Judges one GitHub issue or PR comment, so a reply stays short, readable, and free of agent noise.

## Behavior

[Requirement 0001](docs/requirements/0001-comments-stay-short-and-clean.md)

## Profile

[House](../../docs/requirements/0019-house-style-checks-run-apart.md)

## Example

```
fitness comment-structure
fitness comment-structure --body "text"
```

```json
{
  "comment": {
    "maxWords": 100,
    "maxTables": 1
  }
}
```
