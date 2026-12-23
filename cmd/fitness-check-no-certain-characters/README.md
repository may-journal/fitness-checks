# no-certain-characters

Fails the characters a repo chooses in copy, and the em dash alone by default.

## Behavior

[Requirement 0001](docs/requirements/0001-copy-holds-no-chosen-character.md)

## Profile

[Local](../../docs/requirements/0019-the-local-profile-runs-apart.md)

## Example

```
fitness no-certain-characters
```

```json
{
  "noCertainCharacters": {
    "characters": ["U+2014"]
  }
}
```

```json
{
  "noCertainCharacters": {
    "characters": ["U+2014", "U+2013", "-"]
  }
}
```
