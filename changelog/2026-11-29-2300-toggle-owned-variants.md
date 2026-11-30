### 2026.11.29.2300

> A SwiftUI catalog keeps one page per requirement state, so a preview that repeats what a toggle shows now fails.

- Feat: new `toggle-owned-variants` check fails a `#Preview` that calls `preferredColorScheme`, `dynamicTypeSize`, `previewDevice` or a similar modifier.
- Feat: it fails a preview named for dark, light, large, text size, landscape or portrait.
- Feat: `toggleOwnedVariants.modifiers`, `words` and `allow` configure it.
- Docs: requirement 0001 and the README state the rules.
