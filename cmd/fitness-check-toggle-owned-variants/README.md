# toggle-owned-variants

Fails a SwiftUI `#Preview` that sets what a Storybook header toggle already shows ([#53](https://github.com/may-journal/fitness-checks/issues/53)). A catalog keeps one page per requirement state, and its toggles set color scheme, text size and orientation. A page for dark mode or a large text size only multiplies pages. The Swift language module reads each preview with its own lexer, so no Swift toolchain is needed.

## Behavior

[Requirement 0001](docs/requirements/0001-previews-leave-toggled-variants-to-the-toggles.md)

## Notes

A preview fails when its body calls a modifier in `toggleOwnedVariants.modifiers`. It also fails when its name holds a phrase in `toggleOwnedVariants.words`, whole and ignoring case. A failure reads:

```
App/BadgeView.swift:30 - preview "0010.2 dark" sets what a toggle shows; delete it and use the toggle
```

The fix is to delete the preview and use the toggle. A component that always draws dark, such as a lock screen, is a false positive. Allow it with a `file:name` pattern and a reason, with no comment marker.

The check reads only the `#Preview` macro. A legacy `PreviewProvider` struct and a `traits:` argument are out of scope. A preview named for a product word such as "Darkroom" passes, since a word matches whole.

The check shares nothing with `swift-storybook-requirements`, which names pages, or with the shared-samples and `static var` rules of [#52](https://github.com/may-journal/fitness-checks/issues/52).

## Example

```
fitness toggle-owned-variants
```

Run `fitness explain toggle-owned-variants` for what each key does. This sets each key to its default:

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
