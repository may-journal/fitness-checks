### 2026.12.31.1730

> An app never markets a feature that no test proves.

- Feat: `swift-marketed-features` fails a feature in `marketing/releases` whose requirement is missing, removed or has no Swift test.
- Feat: It fails a moment that the requirement's test never names, and a key that the release file does not define.
- Feat: A use case can name its parts in one `Parts:` line under its Why, and a part that no doc has fails.
