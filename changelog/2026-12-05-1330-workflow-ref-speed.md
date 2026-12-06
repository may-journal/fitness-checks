### 2026.12.05.1330

> The workflow ref check answers in a blink once it has verified a repo's calls, so a commit no longer waits on GitHub.

- Perf: `workflow-ref-exists` remembers each call GitHub verified, and a run whose calls are all remembered asks GitHub nothing.
- Perf: a call at a tag or branch reads its ref and its likely next path side by side.
- Feat: a call pinned to a full sha is remembered for good.
- Feat: a tag or branch call is remembered for 24 hours, and never in CI.
- Docs: requirement 0002 of `workflow-ref-exists` states what is remembered, each rule with a case.
