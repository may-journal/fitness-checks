### 2026.12.14.2300

> A commit whose diff adds fewer than three words passes `changelog-updated` when its entry names each of them.

- Fix: `changelog-updated` needs as many shared words as the rest of the diff holds, up to three.
- Fix: its failure names the number of words it needs.
- Test: requirement 0001.1.3 proves a two word change passes when its entry names both words.
