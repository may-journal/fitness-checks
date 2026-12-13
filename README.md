# fitness-checks

The fitness checks that the [fitness-runner](https://github.com/may-journal/fitness-runner) engine runs.

Each check is a program in `cmd/fitness-check-<name>`, and its README links its requirements. The [architecture](docs/architecture/03-components.md) places each check, and [docs/requirements](docs/requirements) holds this repo's own requirements. [tests/requirements.sh](tests/requirements.sh) runs the requirement suite.

## Release index

Each check's major tag, `fitness-check-<name>-vN`, follows its newest release of that major, which [scripts/release-major.sh](scripts/release-major.sh) moves after each run. The release `fitness-check-index` holds `index.json`, at `https://github.com/may-journal/fitness-checks/releases/download/fitness-check-index/index.json`, which [scripts/release-index.sh](scripts/release-index.sh) writes from the published releases. A check is its folder name without `fitness-check-`. An artifact is a tar of one program, keyed `<os>-<arch>` for linux and darwin on amd64 and arm64.

```json
{
  "format": 1,
  "repository": "may-journal/fitness-checks",
  "checks": {
    "gofmt": {
      "latest": "1.2.0",
      "majors": { "1": "1.2.0" },
      "versions": {
        "1.2.0": {
          "tag": "fitness-check-gofmt-v1.2.0",
          "files": "\\.(go)$",
          "exclude": "(^|/)(testdata|vendor)/",
          "artifacts": {
            "linux-arm64": { "url": "https://github.com/.../fitness-check-gofmt-v1.2.0-linux-arm64.tar", "sha256": "0f3a...", "gz": { "url": "https://github.com/.../fitness-check-gofmt-v1.2.0-linux-arm64.tar.gz", "sha256": "9c1d..." } }
          }
        }
      }
    }
  }
}
```

An installer reads `majors` for a major, takes `versions[version].artifacts[<os>-<arch>]`, and checks the download against its `sha256`. `versions` holds only the version each major names, so an older exact pin installs from its own tag. `format` rises only for a change that breaks a reader. An artifact may also hold `gz`, its tar's gzip with its own `url` and `sha256`, which an installer may fetch instead.

A version may also hold `files`, `exclude`, `needs` and `requires`, copied from its `<tag>.describe.json` release asset. They say which files reach the check and what else it requires, as fitness-runner's `checkkit.Describe` defines them. An engine can then fetch only the checks a run reaches. A version released before them, or one the index omits, holds none, which an engine reads as a check every file reaches.

## License

[MIT](LICENSE)
