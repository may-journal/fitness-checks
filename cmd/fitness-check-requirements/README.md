# requirements

Enforces docs/requirements in every repo a language module covers.

Run `fitness explain requirements` for its keys and their defaults.

## Behavior

[Requirements](docs/requirements)

## Template

Copy this into `docs/requirements/NNNN-kebab-title.md`. Each rule is under Rules.

Write it as Biome formats Markdown: blank lines around the `-`, so it never underlines the numerator as a heading. Nest by three spaces.

```
# 0001 Offline Sync

## Why

I can keep writing when signal drops or is lost

## Measurement

users who save locally

-

users who have lost connection

## Requirements

1. Saves offline
   1. GIVEN Writer has no network
      1. WHEN I edit an entry
         1. THEN it is saved locally
2. Keeps uploaded edits
   1. GIVEN Writer has edits saved while offline
      1. WHEN the network returns
         1. THEN the edits upload
      2. WHEN another device opens the entry
         1. THEN it shows the uploaded edits
```

## Example

```
fitness requirements
fitness requirements --fix
```

```json
{
  "requirements": {
    "maxAcceptances": 8,
    "maxSteps": 7,
    "testCommand": ""
  }
}
```
