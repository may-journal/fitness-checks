### 2026.12.13.0200

> No may-journal repo runs anything on a timer, because a check fails any GitHub config with a time trigger.

- Feat: `no-schedule-triggers` fails a workflow whose `on` holds `schedule`, as a map, a list or one event, naming the file and line.
- Feat: it reads each tracked GitHub workflow in any `.github/workflows` folder, so templates count; its code names each config it reads.
- Feat: it fails a Dependabot `schedule` and a Renovate `schedule` or `automergeSchedule` key, in JSON, JSON5 or `package.json`.
- Feat: each failure lists the events to use instead: `push`, `pull_request`, `workflow_run`, `repository_dispatch`, `release` or `check_run`.
- Feat: `workflow_dispatch` alone passes, as does a comment, string or input that says "schedule".
