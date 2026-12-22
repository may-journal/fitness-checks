### 2026.12.22.0345

> Anyone can prove a check bundle or check archive came from this repo's release workflow at a named commit.

- Feat: a new `attest` job, the only one that may sign, attests every bundle archive and check archive the release builds.
- Feat: `scripts/release-verify-attested.sh` reads each published archive back and fails the release unless `gh attestation verify` accepts it.
- Fix: archives stay 14 days so a failed attest job can rerun, and the script refuses a missing archive.
- Docs: the README shows the one command that verifies a bundle.
- Test: requirement 0018.6 proves the attest job alone signs, and that an unproven bundle fails the run.
