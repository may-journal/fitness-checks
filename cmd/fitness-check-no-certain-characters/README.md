# no-certain-characters

Fails the characters a repo chooses in copy, and the em dash alone by default. A repo's copy may ban a character, and a dashed line once reached App Store screenshots. The check reads the copy source files, so a banned character fails before any script composes it into an image.

## Characters

A repo lists the characters that fail under `noCertainCharacters.characters` in `.fitnessrc.json`. Each entry is a code point such as `U+2014` or the character itself. With no list, only the em dash fails.

- `U+2014`, the em dash, also fails a look-alike such as a horizontal bar.
- `U+2013`, the en dash, also fails a figure dash, even in a number range: write `3 to 5` or `3-5`.
- `-`, the hyphen, fails only when used as a dash, as [What fails](#what-fails) says.
- Any other character fails wherever it sits in copy.

## What fails

- A chosen character anywhere in a line of copy. The message names the character it found.
- With the hyphen chosen, a hyphen between two words with a space on both sides, as in `Captions - Photo Journal`.
- With the hyphen chosen, a double hyphen between two words, with spaces or without.

A hyphen with no space around it passes. That covers a compound such as full-screen, a date, a number range and a locale code such as en-US. A CLI flag such as `--version` passes too, since no word sits right before its hyphens.

## Where it reads

It judges every tracked text file. [Requirement 0013](../../docs/requirements/0013-prose-checks-judge-every-text-file.md) says which files are text and which parsers find their copy.

- Markdown gives its prose, with an entity such as `&mdash;` read as its character.
- Markdown front matter, HTML comments, code, link targets, addresses, paths and rules are left out.
- A parsed format gives its values. A string catalog gives no key and no translator comment.
- Source code gives each line with a chosen character outside its comments, which sits in a string literal. A test gives none.
- Any other file that reads as text, such as fastlane metadata, gives each line.

A hyphen in source code is never judged, since it may be a minus sign. A parsed value may hold a command, so only a lone hyphen between plain words is judged there.

## Behavior

[Requirement 0001](docs/requirements/0001-copy-holds-no-chosen-character.md)

## Example

```
fitness no-certain-characters
```

Run `fitness explain no-certain-characters` for what each key does. This sets each key to its default:

```json
{
  "noCertainCharacters": {
    "characters": ["U+2014"]
  }
}
```

This fails the em dash, the en dash and a hyphen used as a dash:

```json
{
  "noCertainCharacters": {
    "characters": ["U+2014", "U+2013", "-"]
  }
}
```
