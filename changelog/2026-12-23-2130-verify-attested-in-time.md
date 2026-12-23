### 2026.12.23.2130

> A release of every check finishes its signature check in time, so a red release run means a real problem.

- Fix: `scripts/release-verify-attested.sh` verifies eight archives at once and prints how many it has verified.
- Fix: one API request fetches the attestation that names every archive, where each archive took three requests.
- Fix: a download that fails or stalls is tried up to five more times before the release fails.
- Test: requirement 0018.6 proves one bad archive among 40 fails the run by name, and a download that fails once is tried again.
