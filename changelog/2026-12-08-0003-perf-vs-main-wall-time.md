### 2026.12.08.0003

> perf-vs-main compares real numbers from both sides, so a slower check fails even before main records processor time.

- Fix: `perf-vs-main` compares wall time on both sides when a runner records no `cpuMs`, and the table says which time it compares.
- Fix: a check main's reports miss fails with why each check needs main's number and the next step.
- Fix: no run passes as a first baseline any more; each limit is main's median plus its margin.
- Feat: a check no main report lists is new, and passes while its median stays within `perfNewCheckMs`, 500 ms by default.
