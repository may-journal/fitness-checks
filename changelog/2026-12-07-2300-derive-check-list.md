### 2026.12.07.2300

> Adding a check changes no requirement test, so a new check touches only its own folder.

- Fix: the requirement tests name each installed check from its folder under `cmd`.
- Fix: the row order test lists only the module checks by name, so a new repo-wide check needs no edit.
- Fix: the summary counts leave out `go-test-coverage`, which runs only by name.
