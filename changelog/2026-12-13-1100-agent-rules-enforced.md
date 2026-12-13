### 2026.12.13.1100

> A new rule in agent instructions names the fitness check that enforces it, or the open Plan that adds one.

- Feat: `agent-rules-enforced` fails a new rule line in agent Markdown with no `{check: <name>}` or `{plan: <URL>}` tag.
- Feat: a tag naming no registered check, or linking a closed or missing Plan, fails; a full scan judges every tag.
- Feat: rewording or deleting an old rule passes, and `agentRulesEnforced.files` adds globs to the default agent Markdown.
- Feat: `markdown-allowlist` counts agent Markdown as owned by `agent-rules-enforced`.
- Test: each case runs the real binary, with GitHub answering saved responses.
