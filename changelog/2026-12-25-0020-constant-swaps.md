### 2026.12.25.0020

> A Swift test can share a repeated text as a constant without a requirement doc change.

- Feat: `requirements` passes a Swift test that only swaps typed text for a constant holding the same text.
- Fix: `repeated-string-literals` and `requirements` no longer block each other's clean-up.
- Test: requirements 0006.4 and 0170.2 prove both.
