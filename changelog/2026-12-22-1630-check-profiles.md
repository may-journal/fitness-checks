### 2026.12.22.1630

> Each check says whether it is universal or in the local profile, so an adopter can run the universal ones alone.

- Build: bump fitness-runner to v1.95.1, whose `--describe` carries a `profile`, and whose `doc-template` fails a view section its template lacks.
- Feat: one list in `internal/program` names the checks in the local profile, and `--describe` looks its own check up there.
- Feat: the shape, prose, diagram, architecture, requirement, changelog, agent rule and CI rule checks declare the local profile.
- Fix: `changelog-updated` finds every replay state file in one git call, where it made up to three.
- Test: requirement 0019 runs `universal` on `tests/examples/happyRepo`, where only the checks in the local profile skip for their profile.
