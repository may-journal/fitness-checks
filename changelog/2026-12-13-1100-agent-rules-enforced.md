### 2026.12.13.1100

> A new rule in agent instructions names the fitness check that enforces it, or the open Plan that adds one.

- Feat: `agent-rules-enforced` fails a new rule line in agent Markdown with no `{check: <name>}` or `{plan: <URL>}` tag.
- Feat: a tag naming no registered check or a closed Plan fails; reworded, moved or deleted rules pass and keep their tags.
- Feat: `markdown-allowlist` counts agent Markdown as owned by `agent-rules-enforced`. A symlinked `AGENTS.md` passes too.
- Feat: a `CLAUDE.md` at any depth, a file or a symlink, fails; its content moves into `AGENTS.md`.
- Test: each case runs the real binary, a symlinked `CLAUDE.md` among them; requirement 0008 no longer asks READMEs to name `fitness explain`.
