# toggle-owned-variants

Fails a SwiftUI `#Preview` that sets what a Storybook header toggle already shows.

Run `fitness explain toggle-owned-variants` for its keys and their defaults.

## Behavior

[Requirement 0001](docs/requirements/0001-previews-leave-toggled-variants-to-the-toggles.md)

## Example

```
fitness toggle-owned-variants
```

```json
{
  "toggleOwnedVariants": {
    "modifiers": [
      "preferredColorScheme",
      "dynamicTypeSize",
      "previewDevice",
      "previewInterfaceOrientation",
      "previewLayout(.fixed",
      "environment(\\.colorScheme",
      "environment(\\.sizeCategory"
    ],
    "words": ["dark", "light", "large", "largest", "text size", "landscape", "portrait"],
    "allow": []
  }
}
```
