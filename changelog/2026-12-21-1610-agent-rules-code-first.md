### 2026.12.21.1610

> An agent rule lands only after the check that enforces it, and a PR into another branch sits in a native stack.

- Feat: `agent-rules-enforced` fails an added or edited bullet or table row with no `{check: <name>}` tag, whatever its wording.
- Feat: a `plan:` tag on such a line fails. A full scan ignores old ones, so closing a Plan keeps `main` green.
- Feat: the default globs cover every Markdown file in a skill folder. `markdown-allowlist` still wants each page beside `SKILL.md` allowed.
- Feat: `pr-native-stack` reads each PR's base in one `gh` call and fails a non-default one that no native stack holds.
- Fix: a file renamed into agent Markdown has each rule judged, and a wrapped bullet is judged whole.
