### 2026.12.18.1830

> A bug that gets fixed stays fixed, because every fix PR proves itself with a test that fails without it.

- Feat: the new `fix-has-failing-test` check judges every PR titled `fix` or `fix(scope)`, in any case.
- Feat: such a PR must change a Go test that passes on its head, and one must fail on the base commit.
- Feat: a fix no test can show, such as a build fix, opts out with `No failing test: <reason>` in its description.
- Test: requirement 0001 of `fix-has-failing-test` fixes a Go bug in a PR and replays the PR through `gh`.
