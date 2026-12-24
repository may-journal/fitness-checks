### 2026.12.23.2345

> A Storybook page that draws its words from the docs keeps showing the right WHEN when a doc changes.

- Feat: `swift-storybook-requirements` fails a `StorybookBranches` call that leaves out a WHEN of its acceptance.
- Feat: it fails a branch ID the doc or the acceptance lacks, and an ID that is no plain literal.
- Feat: it fails a nested page or a branch that stays the same while its WHEN takes another number.
- Perf: it compares the docs with their base in as many git calls for many docs as for one.
- Test: requirements 0003.1, 0003.2 and 0021.1 prove the rules and the calls.
