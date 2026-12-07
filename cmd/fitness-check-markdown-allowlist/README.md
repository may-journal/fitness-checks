# markdown-allowlist

Keeps Markdown and text files where a repo allows them, so its text holds one copy of the architecture and the requirements. A rule belongs in a fitness check and a note in an issue or pull request comment. Each `.md`, `.mdx` or `.txt` file that no allowlist glob matches fails. The failure names the path, why the rule exists and the next step.

## Behavior

[Requirement 0001](docs/requirements/0001-text-files-stay-on-the-allowlist.md)

## Allowlist

Each glob matches a path from the repo root, or from the package root that owns it, with [doublestar](https://github.com/bmatcuk/doublestar) syntax. A repo's `markdownAllowlist.allow` replaces the default list. A file in a requirement folder that the `requirements` check reads always passes. So does a file a Go `//go:embed` names, one git ignores, and one `.gitattributes` marks `linguist-generated`.

## Example

```
fitness markdown-allowlist
```

Run `fitness explain markdown-allowlist` for what each key does. This sets each key to its default:

```json
{
  "markdownAllowlist": {
    "allow": [
      "**/README.md",
      "docs/architecture*",
      "docs/architecture*/**",
      "docs/requirements/**",
      "LICENSE*",
      "CHANGELOG.md",
      "changelog/**",
      "tests/**",
      ".github/**"
    ]
  }
}
```
