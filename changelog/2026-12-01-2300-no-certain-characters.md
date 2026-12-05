### 2026.12.01.2300

> A character a repo bans from its copy fails before it ships, so no dashed line reaches a store listing or a screenshot.

- Feat: `no-certain-characters` fails the characters listed under `noCertainCharacters.characters` in the copy of any text file, or the em dash alone by default.
- Feat: it reads Markdown prose, parsed values, plain copy such as fastlane metadata, and the string literals of source code.
- Fix: nine checks print their messages with no dash, and no check's README holds one.
- Fix: `text-readability` names its README by the path this repo holds.
- Docs: requirement 0001 of `no-certain-characters` states the rules, each with a case.
