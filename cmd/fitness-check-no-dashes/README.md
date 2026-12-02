# no-dashes

Fails a dash in copy: an em dash, an en dash, or a hyphen used as one. User-facing copy holds no dash, and a dashed line once reached App Store screenshots. The check reads the copy source files, so a dash fails before any script composes it into an image.

## What fails

- An em dash, `U+2014`, or a look-alike such as a horizontal bar, anywhere in a line of copy.
- An en dash, `U+2013`, or a figure dash, even in a number range: write `3 to 5` or `3-5`.
- A hyphen between two words with a space on both sides, as in `Captions - Photo Journal`.
- A double hyphen between two words, with spaces or without.

A hyphen with no space around it passes. That covers a compound such as full-screen, a date, a number range and a locale code such as en-US. A CLI flag such as `--version` passes too, since no word sits right before its hyphens.

## Where it reads

It judges every tracked text file. [Requirement 0013](../../docs/requirements/0013-prose-checks-judge-every-text-file.md) says which files are text and which parsers find their copy.

- Markdown gives its prose, with an entity such as `&mdash;` read as its character.
- Markdown front matter, HTML comments, code, link targets, addresses, paths and rules are left out.
- A parsed format gives its values. A string catalog gives no key and no translator comment.
- Source code gives each line with a dash glyph outside its comments, which sits in a string literal. A test gives none.
- Any other file that reads as text, such as fastlane metadata, gives each line.

A hyphen in source code is never judged, since it may be a minus sign. A parsed value may hold a command, so only a lone hyphen between plain words is judged there.

## Behavior

[Requirement 0001](docs/requirements/0001-copy-holds-no-dash.md)

## Example

```
fitness no-dashes
```

It reads no `.fitnessrc.json` key.
