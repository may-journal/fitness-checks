### 2026.12.22.1630

> Each check says whether it is universal or house style, so an adopter can run the universal ones alone.

- Build: bump github.com/may-journal/fitness-runner/go from v1.93.0 to v1.95.1, whose `--describe` handshake carries a check's `profile`.
- Feat: a check's README names its profile under a Profile heading, and `--describe` reads it there, as it reads the summary.
- Feat: the Plan, Epic, ADR, PR, issue, commit and agent rule checks declare the house profile.
- Feat: so do the prose, Markdown and Mermaid style checks, the architecture, requirement and changelog checks, and house CI rules.
- Test: requirement 0019 runs `universal` on `tests/examples/happyRepo`, where each house style check skips for its profile and every other check runs.
