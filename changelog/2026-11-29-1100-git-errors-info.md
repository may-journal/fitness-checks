### 2026.11.29.1100

> Views are written from a repo's Go, Node, Swift or Java code. Metadata checks report unreadable input as info.

- Feat: `architecture-model-go`, `-node`, `-swift` and `-java` each print the model one language's code states with `--model`, each part at its proving line.
- Feat: `architecture-components --fix` writes the containers and components views from that model, and a stale generated view fails.
- Feat: new `toggle-owned-variants` check fails a SwiftUI `#Preview` that repeats what a toggle shows.
- Feat: the eight metadata checks report a git or file they cannot read as info, never a silent pass.
- Docs: requirements and READMEs state each model, the architecture views, the toggle rules and the files each check judges.
