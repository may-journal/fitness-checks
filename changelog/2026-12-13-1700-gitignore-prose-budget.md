### 2026.12.13.1700

> A commented `.gitignore` and a recorded test fixture no longer fail `prose-budget`.

- Fix: `prose-budget` no longer judges a `.gitignore`, since its comment and pattern pairs counted as paragraphs.
- Fix: `prose-budget` skips every file under a `tests`, `fixtures` or `__fixtures__` folder.
- Docs: `fitness explain prose-budget` names the three fixture folders in its Exclude pattern.
- Test: a recorded answer under a fixture folder passes there too.
- Test: a long sentence in a JSON file outside a fixture folder still fails.
