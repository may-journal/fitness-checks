### 2026.12.07.0100

> The release rules are proven on one small sample repo, so their tests take seconds.

- Test: the 0001 release cases run on a sample repo of three tiny checks, one shared helper and fixed tags.
- Test: the sample is built once per test run and copied for each case.
- Test: no release case clones this repo or reads its real tags.
- Perf: the sample checks print with `os` alone so they link small, and `test-check.sh` runs on a sample copy.
