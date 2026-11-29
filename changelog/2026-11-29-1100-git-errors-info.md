### 2026.11.29.1100

- Feat: `plan-trailer`, `commit-attribution`, `issue-link-once` and `changelog-updated` report a git that cannot answer as info, not as a silent pass.
- Feat: `build-output-untracked` tells git exit 1, not ignored, from exit 128 or a spawn error, which reports info.
- Feat: `release-changelog` reports a `version.txt` it cannot read as info, and a missing one still fails.
- Test: each of the eight metadata checks shows info for an unreadable input and never fails.
