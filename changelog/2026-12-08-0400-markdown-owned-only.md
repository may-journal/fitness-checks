### 2026.12.08.0400

> Every Markdown or text file belongs to a check that judges it, so no free-form page slips in beside the architecture.

- Feat: `markdown-allowlist` drops its folder globs and allows only owned files, plus generated and embedded data.
- Feat: a file no check owns fails, naming the check whose page should hold its facts.
- Feat: `markdownAllowlist.allow` takes exact paths only, and a glob there fails.
- Test: an extra page beside the architecture pages fails, a README in a test folder fails, and each owned file passes.
