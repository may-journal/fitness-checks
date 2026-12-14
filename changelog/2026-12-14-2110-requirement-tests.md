### 2026.12.14.2110

> A repo's requirement tests, set in `requirements.testCommand`, run in the tests stage, so a suite of minutes finishes and reports.

- Feat: the new `requirement-tests` check runs `requirements.testCommand` in the tests stage, which the 60 s fast total no longer stops.
- Fix: `requirements` keeps its doc, map and pair checks in the fast stage and no longer runs the command.
- Docs: a repo whose `checks` list names `requirements` adds `requirement-tests` to keep its suite running.
- Test: requirement 0001 of `requirement-tests` proves the stage, and that `fitness requirements` alone does not run the command.
- Docs: requirement 0012 of `requirements` moves to `requirement-tests` as its requirement 0001.
