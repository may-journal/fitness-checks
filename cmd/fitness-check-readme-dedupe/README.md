# readme-dedupe

Keeps each fact in the Go doc comments on its code, so a README holds only what no nearer file holds.

- [`fitness explain readme-dedupe`](https://github.com/may-journal/fitness-runner#readme) lists its keys

## Behavior

[Requirement 0001](docs/requirements/0001-readmes-hold-no-copy-of-nearer-docs.md)

## Profile

[Local](../../docs/requirements/0019-the-local-profile-runs-apart.md)

## Example

```
fitness readme-dedupe
fitness readme-dedupe --fix
```

```json
{
  "readmeDedupe": {
    "sections": [
      { "heading": "Behavior", "reason": "readme-behavior reads the one link to the requirements here" },
      { "heading": "Example", "reason": "readme-behavior v1 reads the command, flags and keys from its code blocks" }
    ]
  }
}
```
