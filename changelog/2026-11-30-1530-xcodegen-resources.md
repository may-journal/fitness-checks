### 2026.11.30.1530

> An XcodeGen project that lists resources in `sources` no longer fails `architecture-model-swift`.

- Fix: it skips a `sources` entry that is a non-Swift file, a `type: folder` entry or one marked `buildPhase: resources`.
- Fix: it skips a bundle or resource folder only when the folder holds no Swift.
- Fix: a code folder with no Swift source still lists its error.
- Docs: requirement 0001.1.5 and its case state the rule.
