# 0001 Previews Leave Toggled Variants To The Toggles

## Why

I get one Storybook page per requirement state so no page repeats what the header toggles already show.

## Measurement

previews that leave color scheme, text size and orientation to the toggles

-

previews in Swift files

## Requirements

1. A preview sets nothing a toggle owns
   1. GIVEN Developer has a Swift repo with `#Preview` blocks
      1. WHEN a preview calls a default toggle-owned modifier
         1. THEN it fails naming `file:line`
         2. THEN it names the preview plus the toggle to use
      2. WHEN a preview name holds a default toggle-owned word
         1. THEN it fails alike
         2. THEN a word inside a longer word passes
      3. WHEN a preview has no toggle-owned modifier or word
         1. THEN it passes
2. The repo configures what the check owns
   1. GIVEN Developer has a Swift repo with `#Preview` blocks
      1. WHEN the repo sets `toggleOwnedVariants.modifiers` or `words`
         1. THEN the list replaces the default
      2. WHEN an allow pattern with a reason matches a whole `file:name`
         1. THEN that preview passes
      3. WHEN an allow pattern has no reason
         1. THEN the check fails naming the pattern
         2. THEN a pattern that does not compile fails alike
3. Edits elsewhere leave it be
   1. GIVEN Developer has run it on a repo
      1. WHEN a file it never reads changes
         1. THEN its patterns leave that file out
         2. THEN it requires no whole repo
