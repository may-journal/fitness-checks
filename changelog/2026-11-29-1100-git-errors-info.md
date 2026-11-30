### 2026.11.29.1100

> A repo's containers and components views are written from its Go, Node, Swift or Java code, and metadata checks report unreadable input as info.

- Feat: `architecture-contract --model` prints the model a Go, Node, Swift or Java repo's code states, each part at its proving line.
- Feat: `architecture-components --fix` writes the containers and components views from that model, and a stale generated view fails.
- Feat: new `toggle-owned-variants` check fails a SwiftUI `#Preview` that repeats what a toggle shows.
- Feat: the eight metadata checks report a git or file they cannot read as info, never a silent pass.
- Docs: requirements and READMEs state each model, the generated views and the toggle rules.
