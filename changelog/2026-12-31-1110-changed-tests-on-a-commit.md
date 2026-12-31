### 2026.12.31.1110

> A commit runs the requirement tests its Swift files need, so a broken one shows before the push.

- Feat: `requirement-tests` runs the changed files' tests on a commit, and a failed test stops the commit.
- Feat: `requirements.testFolders` names each test folder and its command. Without it, a commit runs no test.
- Feat: `fitness requirement-tests --changed` runs the same tests before a commit.
- Fix: a test that fails in Xcode is named, on a push as well.
- Test: real commits in a small app prove which tests run.
