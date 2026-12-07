### 2026.12.07.0000

> Every run judges the repo afresh: no check reuses an earlier run's pass.

- Fix: `go-test` runs `go test -count=1` on every run, so neither `passed-runs` nor go's test cache stands in for a run.
- Fix: `go-vet` runs `go vet` on every run and keeps no pass in `passed-runs`.
- Fix: `workflow-ref-exists` asks GitHub about every call on every run, and keeps no verified call in its cache folder.
- Perf: `workflow-ref-exists` reads every call side by side, with no limit of eight.
- Chore: `scripts/bench-suite.sh` times the full suite on two checkouts with hyperfine, taking turns, and reuses nothing between runs.
