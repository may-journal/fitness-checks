### 2026.12.18.1930

> Every check ships a small repo it fails, so a tool can measure what each check says when it blocks.

- Feat: each check folder holds `testdata/failing.txtar`, a whole repo the full suite fails on that check alone.
- Feat: each check release publishes its failing example as `<tag>.failing.txtar` beside the programs.
- Docs: the README links the Go doc that says how a new check adds its failing example.
- Test: requirement 0018 runs the suite on every example and fails when one passes, fails another check or is missing.
