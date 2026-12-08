# markdown-allowlist

Keeps each Markdown and text file to one a check owns, so a repo's text holds one copy of the architecture and requirements. A rule belongs in a fitness check and a note in an issue or pull request comment. A Markdown, `.mdx` or `.txt` file no check owns fails. The failure names the path, why the rule exists and the check whose page should hold its facts.

## Behavior

[Requirement 0001](docs/requirements/0001-text-files-stay-on-the-allowlist.md)

## Owned files

Each check declares the exact files it owns in `internal/owned`. The architecture checks own the numbered pages in `docs/architecture`, and `requirements` owns the requirement docs. `changelog` owns its entries and `CHANGELOG.md`, `readme-behavior` owns each README outside a test folder, `doc-template` owns templates, and `release-changelog` owns `version.txt`. `prettier` owns the synced `.github/fitness-setup.md`, and `requirements` owns the fixtures in `tests/examples`.

A file a Go `//go:embed` comment names outside `testdata` passes as data. So does a file git does not track, and one `.gitattributes` marks `linguist-generated`. A repo lists any other file by its exact path in `markdownAllowlist.allow`; a glob there fails.

Markdown means any ending GitHub renders, in any case. A scoped run, such as a pull request or a hook, judges only its changed text files. A full scan, or a change to `.fitnessrc.json`, `.gitattributes`, `.gitignore` or a Go file, judges every text file.

## Example

```
fitness markdown-allowlist
```

Run `fitness explain markdown-allowlist` for what each key does. This sets each key to its default:

```json
{
  "markdownAllowlist": {
    "allow": []
  }
}
```
