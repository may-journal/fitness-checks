# Security policy

## Report a flaw in private

Please do not open a public issue for a security flaw in a check.

Report it through GitHub's private reporting instead: open the [Security tab](https://github.com/may-journal/fitness-checks/security) and choose "Report a vulnerability", or go straight to [a new advisory](https://github.com/may-journal/fitness-checks/security/advisories/new).

Say which check, what you found, how to reproduce it, and which release you ran. We answer in the advisory.

## Versions that get fixes

Fixes ship in a new release of the current major version, `v1`. A repo that pins `"*": "v1"` under `checkVersions` gets the fix on its next run. An older exact version gets no separate fix.

## What a check may do

Every check runs with the rights of the person or job that runs fitness, with no sandbox. The [threat model](https://github.com/may-journal/fitness-runner/blob/main/.github/SECURITY.md#threat-model) in the engine's security policy says which code runs with which rights and secrets.
