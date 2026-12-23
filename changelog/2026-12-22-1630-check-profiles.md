### 2026.12.22.1630

> Each check says whether it is universal or in the local profile, so an adopter can run the universal ones alone.

- Build: bump fitness-runner to v1.95.1, whose `--describe` carries a `profile`, and whose `doc-template` fails a view section its template lacks.
- Feat: a check's README names its profile under a Profile heading, `--describe` reads it there, and a link naming no profile fails.
- Feat: the shape, prose, diagram, architecture, requirement, changelog, agent rule and CI rule checks declare the local profile.
- Fix: `changelog-updated` finds every replay state file in one git call, so a large diff starts git fewer times.
- Test: requirement 0019 runs `universal` on `tests/examples/happyRepo`, where each check in the local profile skips and every other check runs.
