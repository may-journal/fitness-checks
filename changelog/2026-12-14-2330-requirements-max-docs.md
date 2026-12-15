### 2026.12.14.2330

> A repo's requirement docs stay few, since `requirements` fails past the `requirements.maxDocs` cap the repo sets.

- Feat: `requirements.maxDocs` caps the requirement docs a repo holds across every package, with no cap when unset.
- Feat: past the cap, `requirements` fails naming the count, the cap and every doc.
- Feat: a repo of docs with no test in a known language meets the cap too.
- Test: requirement 0004.1.5 proves no cap, a repo at its cap, a repo past it and a repo of docs alone.
