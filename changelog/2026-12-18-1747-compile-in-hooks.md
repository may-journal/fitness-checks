### 2026.12.18.1747

> The hooks stop a change that breaks the build, a Release build or a workflow file before it leaves the machine.

- Feat: the new `compile-in-hooks` check builds Debug in the commit hook; the push hook adds Release and parses every workflow.
- Feat: each folder builds with its package.json `typecheck` or `build` script, else `make build`, else its language default, such as `go build`.
- Feat: XcodeGen projects generate before the Xcode build, Gradle runs `classes`, and Maven compiles offline, then online when its cache lacks a dependency.
- Feat: `compile.debug` and `compile.release` in `.fitnessrc.json` each replace their own build's defaults, and a repo no default fits shows info naming `compile.debug`.
- Feat: a failing build names its first ten errors, then how many more and the command that shows them.
