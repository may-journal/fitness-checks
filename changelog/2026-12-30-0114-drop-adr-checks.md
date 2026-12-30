### 2026.12.30.0114

> Decisions live in issues, so no check ties them to code anymore.

- Feat: drop `adr-checks`, which paired each `ADR` issue with a check. A fitness function now stands on its own name.
- Fix: `requirements` links the issue behind its one-doc rule, where its old link was dead.
- Test: requirement 0004.4 proves the new link, and 0001.2 fails a recorded test time whose check is gone.
- Fix: the requirement suite judges only the programs built here. A deleted check no longer returns from the published bundle.
