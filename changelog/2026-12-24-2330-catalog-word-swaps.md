### 2026.12.24.2330

> A test may read its words from the String Catalog without a requirement doc change.

- Feat: `requirements` passes a Swift test that only swaps typed words for their catalog reference.
- Test: requirement 0006.3 proves it, with five edits that still need a doc.
- Test: requirement 0170 runs it beside `localized-text`, which asks for that edit.
