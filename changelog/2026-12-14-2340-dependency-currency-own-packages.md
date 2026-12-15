### 2026.12.14.2340

> A monorepo whose workspaces depend on its own unreleased version passes `dependency-currency`.

- Fix: `dependency-currency` skips a dependency named by the root or a workspace `package.json`, since the repo sets its version.
- Fix: a root ahead of its latest npm version, with a workspace peering on it, no longer fails.
- Test: requirement 0001.1.2 proves a workspace peer on a root ahead of npm passes.
