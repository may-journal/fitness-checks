### 2026.12.13.0100

> A sync PR passes `cspell` in a repo that keeps its own word list.

- Fix: `cspell` leaves out `.github/synced-files.json`, which the sync writes.
- Fix: its fastlane file names no longer fail as unknown words.
- Test: requirement 0001.3.2 covers the manifest.
- Fix: the `requirements` README example sets `testCommand` to its default, so `readme-behavior` passes on main.
