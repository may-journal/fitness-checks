### 2026.12.06.1520

> A README edit in this repo no longer runs the release script tests again, so `go-test` answers in seconds.

- Perf: the release script tests move to `scripts/requirements`, which reads no doc, so go's test cache keeps them across a doc edit.
- Perf: the size check keeps its programs between runs, so go links again only a changed one.
- Test: requirement 0015 proves the script tests read each script and Go file they start, so an edit to one runs them again.
- Perf: the scripts and the per-check describe tests start in a subfolder, since the top folder's listing changes with each doc saved there.
