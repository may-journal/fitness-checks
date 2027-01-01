### 2027.01.01.1641

> Linking the words of a requirement doc needs no test change.

- Feat: `requirements` passes a requirement doc whose only change puts Markdown links on its words, takes them off, or points them elsewhere.
- Feat: A changed word still fails, inside a link or beside one.
- Docs: requirement 0006 says that linking the same words needs no partner.
- Feat: A link written as code, and a link definition that no link uses, stay words.
- Fix: Indented code inside a list item is code, so a link there stays words.
