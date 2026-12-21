### 2026.12.21.1550

> An npm monorepo names the package.json properties its packages must repeat, and duplicate-code stops counting them

- Feat: `duplicateCode.packageJsonProperties` in `.fitnessrc.json` lists the top-level `package.json` properties whose repeated lines never count
- Feat: the list works only where the root `package.json` declares `workspaces`, and it has no default
- Test: a monorepo passes with the list and fails without it, and a repo that is no monorepo fails despite it
- Test: a repeated property off the list still counts
- Feat: listed lines stay in the scanned total, and the list covers every `package.json` in the repo
