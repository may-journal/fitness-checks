### 2026.12.19.1130

> The org word list keeps the owner's account name only, and the tests use public names.

- Fix: `org.txt` drops an internal agent name, so a repo that uses it lists it in its own `cspell.json`.
- Test: requirement 0001 of `cspell` proves the agent name Claude passes from the shared English list.
- Test: requirement 0003 of `workflow-ref-exists` calls a public repo's workflow at a tag.
- Docs: requirement 0001 of `cspell` names Claude as an agent name that passes.
