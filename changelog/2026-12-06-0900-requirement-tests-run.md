### 2026.12.06.0900

> The requirements check runs a repo's requirement tests and fails on any failed test.

- Feat: `requirements.testCommand` names the command that runs the tests, such as `make requirements`, and the check runs it once the docs and tests map.
- Feat: a failed run names each failed test and compile error its output holds.
- Feat: Actions and the commit hook report info that the command did not run.
- Docs: requirement 0007 and the check README state the rule, each step with a case.
