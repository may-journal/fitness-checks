### 2026.12.18.1747

> The hooks stop a change that breaks the build, a Release build or a workflow file before it leaves the machine.

- Feat: the new `compile-in-hooks` check runs an incremental Debug build in the commit hook: `go build -o /dev/null ./...`, `tsc --noEmit`, `xcodebuild` or `swift build`.
- Feat: the push hook adds a Release build, `xcodebuild` or `swift build -c release` by default, and parses every workflow YAML file.
- Feat: `compile.debug` and `compile.release` in `.fitnessrc.json` replace the defaults, and the commit hook notes unstaged sources it built.
- Feat: a failing build names its first ten errors, then how many more and the command that shows them.
- Test: requirement 0001 of `compile-in-hooks` commits a Go change that does not compile through the installed hook and sees it blocked.
