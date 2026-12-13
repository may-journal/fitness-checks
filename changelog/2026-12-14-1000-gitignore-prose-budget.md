### 2026.12.14.1000

> A `.gitignore` with a comment above every pattern passes at any length.

- Fix: `prose-budget` no longer judges a `.gitignore`, since its comment and pattern pairs counted as paragraphs.
- Docs: `gitignore-why` stays the one check that judges a `.gitignore`.
- Test: a `.gitignore` of eight commented patterns passes `prose-budget` and `gitignore-why`.
