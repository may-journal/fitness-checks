# markdown-allowlist

Keeps Markdown and text files where a repo allows them, so its text holds one copy of the architecture and the requirements.

## Behavior

[Requirement 0001](docs/requirements/0001-text-files-stay-on-the-allowlist.md)

## Profile

[House](../../docs/requirements/0019-house-style-checks-run-apart.md)

## Example

```
fitness markdown-allowlist
```

```json
{
  "markdownAllowlist": {
    "allow": ["data/**/*.txt"]
  }
}
```
