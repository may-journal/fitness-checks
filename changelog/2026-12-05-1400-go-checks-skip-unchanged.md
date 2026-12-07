### 2026.12.05.1400

> A repo whose Go code has not changed since it last passed is judged in milliseconds, with no wait on Go.

- Perf: `go-test` and `go-vet` remember a pass and skip `go test` and `go vet` until a file, a Go setting or the environment changes.
- Perf: a run with `CI` set never skips, and a failure is never remembered.
- Perf: the hash reads only the files git sees as changed, and of the ignored files only those the Go build reads.
- Docs: requirement 0002 of each check states when a repo is judged again, each case with a test.
- Chore: [scripts/measure-go-rerun.sh](https://github.com/may-journal/fitness-checks/blob/b19a5cf8d8afe2f2f3d15e3bf7cf1778d1f2db9e/scripts/measure-go-rerun.sh) times both checks on a copy of a repo, unchanged and after a change.
