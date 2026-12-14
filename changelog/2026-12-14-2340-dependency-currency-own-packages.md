### 2026.12.14.2340

> A monorepo whose workspaces depend on its own unreleased version passes `dependency-currency`.

- Fix: `dependency-currency` skips a dependency named by the root or a workspace `package.json`, since the repo sets its version.
- Fix: it no longer queries the registry for those packages.
- Test: requirement 0001.1.2 proves a workspace peer on a root ahead of npm passes.
