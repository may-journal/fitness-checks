### 2026.12.14.2345

> The version stamp in a `changelog-updated` entry heading no longer counts as words about the change.

- Fix: `changelog-updated` leaves the version stamp out of the words an entry shares with the diff.
- Fix: an entry that adds only its heading passes when nothing else changes.
- Test: requirement 0001.1.4 proves the stamp matches nothing and a two word diff asks for both words.
- Test: requirement 0001.1.3 is one test again, covering each way an entry passes.
