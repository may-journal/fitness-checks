### 2026.12.13.0200

> No may-journal repo runs anything on a timer, because a check fails any GitHub config with a time trigger.

- Feat: `no-schedule-triggers` fails a workflow whose `on` holds `schedule`, as a map, a list or one event, in any `.github/workflows` folder.
- Feat: it fails a Dependabot `schedule` and a Renovate `schedule` or `automergeSchedule` key in JSON, JSON5 or `package.json`, naming the file and line.
- Feat: each failure lists the events to use instead; `workflow_dispatch` alone passes, as does a comment, string or input that says "schedule".
- Build: a fitness-runner release sends `fitness-runner-released`, and the Engine bump workflow opens the `go.mod` bump and closes older ones.
- Build: `.github/dependabot.yml` and its daily run are gone.
