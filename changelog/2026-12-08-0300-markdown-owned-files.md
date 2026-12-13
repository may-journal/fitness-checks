### 2026.12.08.0300

> Each check that judges Markdown declares the exact files it owns, so markdown-allowlist can later drop its folder globs.

- Feat: `markdown-allowlist` passes every file a check owns, whatever a repo's globs say.
- Feat: owned files are numbered architecture pages, requirement docs, changelog entries, `version.txt`, doc templates and READMEs outside test folders.
- Feat: the synced `.github/fitness-setup.md` and `tests/examples` fixtures count as owned too.
- Test: each owned kind passes, a README and a doc template among them, when no glob of the repo matches it.
