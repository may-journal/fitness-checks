### 2026.12.07.1800

> A repo keeps Markdown and text files only where its architecture and requirements live, so rules and notes stop piling up as files.

- Feat: `markdown-allowlist` fails each `.md`, `.mdx` or `.txt` file outside the allowlist, naming its path, why the rule exists and the next step.
- Feat: the default allows READMEs, the architecture, requirement folders, licenses, changelogs, `tests/**` and `.github/**`, and a repo sets its own globs under `markdownAllowlist.allow`.
- Feat: a file a Go `//go:embed` names, an ignored file or a `linguist-generated` file always passes.
