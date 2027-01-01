### 2026.12.31.1455

> `tests-stay-on` reads Go, Java, JavaScript and TypeScript tests too.

- Feat: it finds the ways each language switches off a test, and tests in comments.
- Feat: a Go skip passes when it depends on a condition and gives its reason.
- Fix: a sample test in a Swift `///` comment passes.
- Docs: the README names each language.
