### 2026.11.29.1000

> A measure run that fails now says which command failed and what it printed, so a random failure can be traced.

- Fix: `scripts/measure-checks.sh` prints the exit code and last output of a failing command.
- Fix: a signal that kills a timed command counts as a failure.
- Fix: a failing suite run is reported and still timed.
- Docs: requirement 0001.7 gains a case for a failing run.
