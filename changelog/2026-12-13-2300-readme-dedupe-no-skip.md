### 2026.12.13.2300

> No README skips `readme-dedupe`, so each fact it would keep lives once, in the code docs.

- Feat: `readme-dedupe` fails a config that sets `readmeDedupe.skip`, which is no longer an option.
- Docs: the `index.json` format moves from the root README onto the `releaseIndex` types in `agent-rules-enforced`.
- Docs: the requirement doc template moves from the `requirements` README into the `internal/requirement` package doc, which its message links.
- Test: the root suite parses the template the `requirements` message links.
