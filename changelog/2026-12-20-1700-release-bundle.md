### 2026.12.20.1700

> Each release also publishes every check's newest version as one bundle, so fitness downloads one file instead of one per check.

- Feat: the Release workflow plans a bundle `fitness-bundle-vX.Y.Z` when a check version changes, and still releases each check on its own.
- Feat: `scripts/release-bundle-publish.sh` builds it with the pinned `fitness bundle`, proves each check against its release, and publishes it per platform, off Latest.
- Feat: the release index lists the newest bundle of each major under `bundle`, with each archive's size and the check versions it holds.
- Docs: requirement 0018 states the bundle release, with a test for each acceptance.
