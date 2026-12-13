### 2026.12.13.0100

> A sync PR passes `cspell` in a repo that keeps its own word list.

- Fix: `cspell` leaves out `.github/synced-files.json`, which the sync writes, so its fastlane file names no longer fail as unknown words.
