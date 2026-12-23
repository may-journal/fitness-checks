### 2026.12.23.2050

> An adopter who runs only the universal checks no longer gets this org's document templates or commit rules.

- Feat: `doc-template` and `semantic-commit` join the local profile, so a `universal` run skips both.
- Docs: requirement 0019 states that a repo with no `profiles` runs both profiles.
- Test: `tests/examples/happyRepo` runs with no `profiles`, where both checks still run and pass.
