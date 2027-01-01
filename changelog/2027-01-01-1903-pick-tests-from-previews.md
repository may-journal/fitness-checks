### 2027.01.01.1903

> A commit runs the closest tests of an app that draws its Storybook pages as previews.

- Feat: `requirement-tests` reads each `#Preview` named for an acceptance or a WHEN as a page, also through made-up data behind DEBUG.
- Feat: For a file that no page draws, the coverage map in `docs/requirements/coverage.json` picks the ten tests that run the fewest files.
- Feat: A commit runs at most 60 tests, the closest first. Info says how many it leaves to a push.
- Docs: requirement 0002 of `requirement-tests` states both limits, and its README links all its requirements.
- Test: a small app with two previews and a coverage map shows which tests each commit runs.
