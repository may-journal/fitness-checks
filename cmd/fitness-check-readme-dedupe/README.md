# readme-dedupe

Keeps each fact in the code docs, the Go doc comments on its code. A README holds only what no nearer file holds.

- [`fitness explain readme-dedupe`](https://github.com/may-journal/fitness-runner/blob/main/llms.txt) lists its keys

## Behavior

[Requirement 0001](docs/requirements/0001-readmes-hold-no-copy-of-nearer-docs.md)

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
    ],
    "skip": [{ "path": "README.md", "heading": "Release index", "reason": "a script names this section as its home" }]
  }
}
```
