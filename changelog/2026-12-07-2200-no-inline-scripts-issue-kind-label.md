### 2026.12.07.2200

> Throwaway inline scripts and mislabeled issues fail a check instead of slipping past review.

- Feat: `no-inline-scripts` fails a Bash command that feeds an interpreter inline code, such as `python -c` or `bash <<`.
- Feat: `no-inline-scripts` fails a redirect or `tee` that writes a script file outside `scripts/`, naming where to save it.
- Feat: `issue-kind-label` fails a `[Kind]` title without its kind label, or a kind label without its `[Kind]` title.
- Feat: `noInlineScripts` keys tune what counts as a throwaway script, and `issueKindLabel.prefixes` adds or drops a title prefix.
- Fix: `no-inline-scripts` also catches inline code behind `if`, `env` or `bash -o`, and `issue-kind-label` matches labels in any case.
