# toggle-owned-variants

Fails a SwiftUI `#Preview` that sets what a Storybook header toggle already shows ([#53](https://github.com/may-journal/fitness-checks/issues/53)).

## Behavior

[Requirement 0001](docs/requirements/0001-previews-leave-toggled-variants-to-the-toggles.md)

## Profile

[House](../../docs/requirements/0019-house-style-checks-run-apart.md)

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
