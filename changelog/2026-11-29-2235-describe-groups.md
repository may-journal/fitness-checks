### 2026.11.29.2235

> A Vitest or Jest suite keeps one describe per requirement doc, so a misnamed group no longer passes.

- Feat: `requirements` fails a test outside any `describe` or inside a nested one, naming the describe to write.
- Feat: it fails a title that is no doc's heading, a repeated title and a test in another doc's describe.
- Feat: it fails a table test or `describe.each` carrying an ID, since its rows repeat it.
- Docs: requirement 0011 and the README section state the rules.
