# Write a check

This guide takes you from an empty folder to a check that runs in a repo. Then it publishes the check for other repos.

The example check, `readme-title`, fails a `README.md` that does not open with a `#` title, and adds one with `--fix`. You need Go and the fitness installer from [fitness-runner](https://github.com/may-journal/fitness-runner).

## 1. Start a Go module

A check is a Go program named `fitness-check-<name>`, built on the `checkkit` package of the engine.

```sh
mkdir my-checks && cd my-checks
go mod init example.com/my-checks
go get github.com/may-journal/fitness-runner/go@v1
mkdir -p cmd/fitness-check-readme-title
```

## 2. Write the check

Save this as `cmd/fitness-check-readme-title/main.go`, then run `go mod tidy`.

```go
// Command fitness-check-readme-title fails a README.md that does not open
// with a title, and adds one with --fix.
package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

func main() {
	checkkit.Main(checkkit.Check{
		Describe: checkkit.Describe{
			Name:    "readme-title",
			Summary: "A README.md opens with a # title.",
			Files:   `^README\.md$`,
		},
		Run: run,
	})
}

func run(root string, args []string) (checkkit.Result, error) {
	path := filepath.Join(root, "README.md")
	text, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return checkkit.Pass(0), nil
	}
	if err != nil {
		return checkkit.Result{}, err
	}
	if strings.HasPrefix(string(text), "# ") {
		return checkkit.Pass(1), nil
	}
	if slices.Contains(args, "--fix") {
		title := "# " + filepath.Base(root) + "\n\n"
		return checkkit.Pass(1), os.WriteFile(path, append([]byte(title), text...), 0o644)
	}
	return checkkit.Found(1, line, checkkit.Finding{
		File:    "README.md",
		Line:    1,
		Rule:    "readme-title",
		Message: "README.md does not open with a # title",
		Fix:     "add a first line such as # my-project, or run fitness readme-title --fix",
	}), nil
}

func line(f checkkit.Finding) string {
	return f.File + ": " + f.Message
}
```

`checkkit.Main` handles the protocol for you. The rest of this guide says what each part means.

## 3. What the engine asks of a check

### `--describe`

The engine starts the program with `--describe` before a run, and the program prints its `Describe` as one JSON line. The engine keeps no list of checks. This line tells it the name, the summary and which files reach the check.

```sh
go build -o bin/ ./cmd/...
bin/fitness-check-readme-title --describe
```

### Which files reach it

- `Files` is a pattern matched against each path. A run skips the check when no file it judges matches.
- `Exclude` is a pattern for paths that never reach it.
- `Requires` names what else the check needs: `repo`, `diff`, `history`, `github` or `network`. A run without one skips the check.

The older `Scope` field still works, and the engine maps it onto these fields. New checks should set `Files` and `Requires` instead.

### Stages

A check is in the `fast` stage unless it sets `Stage: checkkit.StageTests`. Test runners get far more time than fast checks, so only a check that runs a test suite belongs there.

### Profile

A check that judges one org's own conventions sets `Profile: "local"`, which puts it in the local profile. Every other check leaves `Profile` empty and stays universal. In this repo, add the check's name to `LocalChecks` in `internal/program/profile.go` instead, and `--describe` fills the field. A repo whose `profiles` key lists only `universal` skips every check in the local profile, and a repo without the key runs both.

### Findings and the result

The program prints one JSON result on stdout: `ok`, `errors`, `filesChecked` and `findings`. Anything for people goes to stderr.

Each finding names its `file`, `line`, `rule`, a `message` and a `fix`. `checkkit.Found` fails the run with one error line per finding, and passes when there are none.

### `--fix`

The engine passes every argument after the check's name to the check, so `fitness readme-title --fix` hands it `--fix`. The check decides what fixing means. Fix only what one safe edit can fix, and pass once it is fixed.

### Exit codes

- `0`: the check passed.
- `1`: the check found problems.
- `3`: the check could not judge, such as a file it could not read. The run shows info, unless `requiredChecks` names the check.

`checkkit.Main` picks the code. Returning an error from `Run` gives exit `3`.

## 4. Run it in a repo

A repo can run checks it holds itself. Build the program into a folder in that repo. Then add `"localChecks": "checks"` to its `.fitnessrc.json`, keeping any keys already there.

```sh
cd ../my-repo
GOBIN="$PWD/checks" go -C ../my-checks install ./cmd/fitness-check-readme-title
"${FITNESS_INSTALL_DIR:-$HOME/.local/share/fitness}/fitness-install" --version latest -- readme-title
```

With a `README.md` that has no title, the run fails and names the file. Run it again with `--fix`, and the next run passes. Keep the built program out of git.

## 5. Publish a bundle

A bundle puts every check of a module in one program, so other repos install it with one download.

```sh
cd ../my-checks
"${FITNESS_INSTALL_DIR:-$HOME/.local/share/fitness}/fitness-install" --version latest -- bundle --version=v0.1.0
gh release create fitness-bundle-v0.1.0 dist/*
```

`fitness bundle` builds each `cmd/fitness-check-<name>` for macOS and Linux on amd64 and arm64. It writes one archive per platform to `dist`, each with its SHA-256 file. The release tag is the version with `fitness-bundle-` in front.

## 6. Install it from another repo

A repo names the bundle under `bundles` in its `.fitnessrc.json`, by the repo that releases it and its exact version.

```json
{
  "bundles": [{"repo": "example/my-checks", "version": "v0.1.0"}]
}
```

The next run downloads the archive for its platform, checks its SHA-256, and runs the bundle's checks with the rest. A private repo's bundle downloads with the run's GitHub token.

## What stays stable

The Stability section of the [`fitness` command's doc comment](https://github.com/may-journal/fitness-runner/blob/main/go/cmd/fitness/main.go) is the engine's stability promise. It says which parts of the protocol and of `checkkit` an upgrade inside `v1` never breaks.
