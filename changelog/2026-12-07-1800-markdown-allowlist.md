### 2026.12.07.1800

> A repo keeps Markdown and text files only where its architecture and requirements live, so rules and notes stop piling up as files.

- Feat: `markdown-allowlist` fails each Markdown, `.mdx` or `.txt` file outside the allowlist, naming its path, why the rule exists and the next step.
- Feat: the default allows READMEs, the architecture, requirement folders, licenses, changelogs, test fixtures, `.github` and the text files build tools and stores read.
- Feat: a repo sets its own globs under `markdownAllowlist.allow`.
- Feat: a file a Go `//go:embed` comment names, an untracked file or a `linguist-generated` file passes, and globs match in any case.
