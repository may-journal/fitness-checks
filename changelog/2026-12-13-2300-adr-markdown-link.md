### 2026.12.13.2300

> An ADR README may link its issue as one Markdown link, so a repo with ADR checks passes `readme-dedupe` and `adr-checks` together.

- Fix: `adr-checks` reads the ADR issue from a line holding its bare URL or one Markdown link to it.
- Fix: the link rule and the change rule both read either form.
- Fix: a URL or link inside a sentence still links no issue, and the failure names both forms.
- Test: requirement 0001 proves both forms pass and a link inside a sentence fails.
- Test: a relinked Markdown link fails without its check, and a bare URL turned into one passes alone.
