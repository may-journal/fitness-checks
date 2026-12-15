### 2026.12.14.1100

> A recorded test fixture no longer fails `prose-budget`.

- Fix: `prose-budget` skips every file under a `tests`, `fixtures` or `__fixtures__` folder.
- Docs: `fitness explain prose-budget` names the three fixture folders in its Exclude pattern.
- Test: a recorded answer under a fixture folder passes there too.
- Test: a long sentence in a JSON file outside a fixture folder still fails.
