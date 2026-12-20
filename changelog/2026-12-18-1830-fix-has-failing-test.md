### 2026.12.18.1830

> A bug that gets fixed stays fixed, because every fix PR proves itself with a test that fails without it.

- Feat: the new `fix-has-failing-test` check judges every PR titled `fix` or `fix(scope)`, in any case.
- Feat: its changed test must pass on the head and fail on the base, or it opts out with `No failing test: <reason>`.
- Feat: Go tests run alone with `go test`; Swift, JavaScript, TypeScript and Java tests run with `requirements.testCommand`, named by acceptance ID.
- Feat: where `requirement-tests` skips the suite, a Swift app fix reports info naming the pre-push hook or a self-hosted runner.
- Test: requirement 0001 of `fix-has-failing-test` fixes a Go, JavaScript and Swift bug in a PR and replays the PR through `gh`.
