### 2026.11.29.1200

> A changed requirement test passes only beside a changed acceptance, so filler in its doc no longer satisfies pairing.

- Fix: `requirements` pairs a changed test only with a doc whose Requirements section changed.
- Fix: a doc edit outside that section, or a format-only rewrite, no longer lets a changed test through.
- Test: requirement 0006 gains a case that adds Why and extra-section filler naming the test file, and the changed test still fails.
- Docs: the README Pairs section states the rule.
