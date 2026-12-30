### 2026.12.30.2322

> A commit is judged by its own message, so a merge without the AI lines no longer blocks every new branch.

- Fix: `commit-attribution` judges no message before a commit, since git has not written the new one yet.
- Fix: a branch with no commits of its own passes, whatever the last commit on `main` says.
- Test: requirement 0001.4 proves both in a plain `go test`, since CI runs a fix's tests with no fitness installed.
