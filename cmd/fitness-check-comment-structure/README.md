# comment-structure

Judges one GitHub issue or PR comment, so a reply stays short, readable, and free of agent noise.

Run `fitness explain comment-structure` for its keys and their defaults.

## Behavior

[Requirement 0001](docs/requirements/0001-comments-stay-short-and-clean.md)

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
