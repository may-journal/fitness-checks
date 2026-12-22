# text-readability

Fails a text file whose prose scores as hard to read.

## Behavior

[Requirement 0001](docs/requirements/0001-hard-to-read-prose-fails.md)

## Profile

[House](../../docs/requirements/0019-house-style-checks-run-apart.md)

## Example

```
fitness text-readability
fitness text-readability --body-file body.md
```

```json
{
  "textReadability": {
    "maxGrade": 18,
    "maxLix": 60,
    "minWords": 100
  }
}
```
