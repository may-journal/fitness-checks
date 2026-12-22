### 2026.12.22.0600

> A moved tag on another publisher's action can no longer change what this repo's workflows run.

- Fix: every action in `.github/workflows` is named by full commit SHA, with its exact tag in a comment.
- Fix: the fitness-runner token action that mints the release token is pinned the same way.
- Chore: no Dependabot config, since `no-schedule-triggers` forbids its timer; a bump moves the SHA and the tag comment together.
