### 2026.12.15.0045

> A PR that says it is stacked fails `pr-native-stack` unless GitHub holds it in a native stack.

- Feat: `pr-native-stack` reads the PR body, its title, and the PR from `--pr owner/repo#N` or the Actions event.
- Feat: words such as `stacked` or `stacks on` fail unless an open native stack holds the PR; denials, stack traces, code and links pass.
- Feat: a PR that the rest of the sentence links fails when it sits above this PR or in another stack.
- Feat: the check reads GitHub's stacks list, since a PR's own `stack` key reads null, and fails when GitHub errors.
- Test: requirement 0001 runs the installed check with `gh` replayed for each case, a mistyped `--pr` among them.
