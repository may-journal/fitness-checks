### 2026.12.14.1930

> `readme-dedupe` keeps a line that holds one URL alone, so its `--fix` output passes `adr-checks`.

- Fix: a line or list item that is one `http` or `https` URL, bare or in angle brackets, counts as a link.
- Fix: a URL inside a sentence still fails as text, and `--fix` still deletes it.
- Test: requirement 0001 proves `--fix` keeps a bare and an angle-bracket URL line.
