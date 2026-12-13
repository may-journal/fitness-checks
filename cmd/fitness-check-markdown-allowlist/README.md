# markdown-allowlist

Keeps Markdown and text files where a repo allows them, so its text holds one copy of the architecture and the requirements.

Run `fitness explain markdown-allowlist` for its keys and their defaults.

## Behavior

[Requirement 0001](docs/requirements/0001-text-files-stay-on-the-allowlist.md)

## Example

```
fitness markdown-allowlist
```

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
      ".github/**",
      "**/testdata/**",
      "**/fastlane/**",
      "**/requirements*.txt",
      "**/CMakeLists.txt",
      "**/robots.txt",
      "**/llms.txt",
      "**/version.txt"
    ]
  }
}
```
