### 2026.12.14.1800

> `fitness readme-dedupe --fix` keeps the whole first sentence of a summary wrapped over lines, so no README is left cut mid-sentence.

- Fix: the summary's lines join, without their quote markers, until its first sentence ends.
- Fix: a line holding a link joins an open sentence too, and a list item never joins it.
- Fix: `--fix` writes that whole sentence on the summary's first line and keeps a `> ` marker.
- Test: requirement 0001 proves the fix on a plain, a quoted and a link-ended wrapped summary.
