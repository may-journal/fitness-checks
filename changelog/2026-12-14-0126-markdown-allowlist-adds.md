### 2026.12.14.0126

> A repo's `markdownAllowlist.allow` adds to the defaults, which now allow `AGENTS.md`.

- Feat: `markdown-allowlist` allows `AGENTS.md` at the root and in any folder by default.
- Feat: a repo's `markdownAllowlist.allow` adds to the defaults instead of replacing them.
- Feat: a glob in `markdownAllowlist.allow` that repeats a default string exactly fails, and the fix says to delete it.
