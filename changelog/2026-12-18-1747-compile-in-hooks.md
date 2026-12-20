### 2026.12.18.1747

> The hooks stop a change that breaks the build, a Release build or a workflow file before it leaves the machine.

- Feat: the new `compile-in-hooks` check builds Debug in the commit hook; the push hook adds Release, Xcode builds and a workflow parse.
- Feat: each changed package builds with its package.json script, else `make build`, else its language default, from Go to XcodeGen and Maven.
- Feat: a commit build past `compile.commitSeconds`, 30 by default, stops with its processes and shows info; the push hook builds it.
- Feat: `compile.debug` and `compile.release` each replace their own build's defaults, and a repo no default fits shows info naming `compile.debug`.
- Feat: a failing build, Maven and Kotlin included, names its first ten errors, then how many more and the command that shows them.
