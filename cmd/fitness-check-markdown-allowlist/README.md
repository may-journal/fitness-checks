# markdown-allowlist

Keeps Markdown and text files where a repo allows them, so its text holds one copy of the architecture and the requirements. A rule belongs in a fitness check and a note in an issue or pull request comment. A Markdown, `.mdx` or `.txt` file fails when no allowlist glob matches it. The failure names the path, why the rule exists and the next step.

## Behavior

[Requirement 0001](docs/requirements/0001-text-files-stay-on-the-allowlist.md)

## Allowlist

Markdown means any ending GitHub renders, in any case. A scoped run, such as a pull request or a hook, judges only its changed text files. A full scan, or a change to `.fitnessrc.json`, `.gitattributes`, `.gitignore` or a Go file, judges every text file.

Each glob matches a path from the repo root, or from the package root that owns it, with [doublestar](https://github.com/bmatcuk/doublestar) syntax. Globs match in any case, and a repo's `markdownAllowlist.allow` replaces the default list. A file in a requirement folder that the `requirements` check reads always passes. So does a file a Go `//go:embed` comment names outside `testdata`, one git does not track, and one `.gitattributes` marks `linguist-generated`.

A file a check owns passes whatever the globs say. That is a numbered architecture page, a requirement doc, a changelog entry or `CHANGELOG.md`, and a root `version.txt`. It is also a README outside a test folder, a doc template, the synced `.github/fitness-setup.md`, or a fixture in `tests/examples`. Agent instructions, such as `AGENTS.md` or a skill, belong to [agent-rules-enforced](../fitness-check-agent-rules-enforced/README.md).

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
