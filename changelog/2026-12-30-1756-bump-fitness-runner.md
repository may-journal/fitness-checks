### 2026.12.30.1756

> The checks build on fitness-runner v1.102.2.

- Build: bump fitness-runner from v1.102.1.
- Fix: each bump writes a shorter entry, so many of them never fail `duplicate-code`.
- Test: requirement 0016.4 finds no copy between two bumps' entries.
