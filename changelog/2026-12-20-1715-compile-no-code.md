### 2026.12.20.1715

> compile-in-hooks passes with no note on a repo that holds only docs and config.

- Fix: compile-in-hooks notes "no Debug build ran" only when the repo tracks a file a build compiles.
- Fix: `.fitnessrc.json` and workflow files alone no longer count as code to build.
- Test: requirement 0002.2.6 uses a Rust file no default builds, and 0002.2.7 covers a docs-only repo.
