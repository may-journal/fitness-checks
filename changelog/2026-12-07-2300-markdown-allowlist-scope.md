### 2026.12.07.2300

> A branch passes `markdown-allowlist` unless it adds or changes a stray Markdown or text file itself.

- Fix: in a pull request or a hook, `markdown-allowlist` judges only the files the run is given.
- Fix: a branch no longer fails on a stray file that main already holds and the branch leaves alone.
- Fix: a change to `.fitnessrc.json`, `.gitattributes`, `.gitignore` or a Go file still judges every text file.
- Test: requirement tests prove a full scan names that stray file, and an added stray file fails.
