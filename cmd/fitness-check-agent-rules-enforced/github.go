package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/may-journal/fitness-checks/internal/sources"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

// github answers which checks are registered, asking `gh` once however many
// tags a run judges. It runs as `gh`'s login or GH_TOKEN.
type github struct {
	ctx  context.Context
	root string
	// names holds the registered checks once the index is read.
	names map[string]bool
	// stop is the first failure to reach GitHub, after which nothing is
	// asked and tags are left unverified.
	stop error
}

func newGitHub(ctx context.Context, root string) *github {
	return &github{ctx: ctx, root: root}
}

// registered reports whether name is a check: one in the release index, or
// one this repo builds in cmd/fitness-check-<name>.
func (g *github) registered(name string) (bool, error) {
	if _, err := os.Stat(filepath.Join(g.root, "cmd", "fitness-check-"+name, "main.go")); err == nil {
		return true, nil
	}
	if g.names == nil {
		if err := g.readIndex(); err != nil {
			return false, err
		}
	}
	return g.names[name], nil
}

// releaseIndex is index.json, which the release fitness-check-index holds and
// scripts/release-index.sh writes from the bundle tags. It looks like this,
// with a bundle key fitness installs every check from.
//
//	{
//	  "format": 1,
//	  "repository": "may-journal/fitness-checks",
//	  "checks": {
//	    "gofmt": {
//	      "latest": "1.2.0",
//	      "majors": { "1": "1.2.0" },
//	      "versions": {
//	        "1.2.0": {
//	          "tag": "fitness-check-gofmt-v1.2.0",
//	          "files": "\\.(go)$",
//	          "exclude": "(^|/)(testdata|vendor)/",
//	          "artifacts": {
//	            "linux-arm64": {
//	              "url": "https://github.com/.../fitness-check-gofmt-v1.2.0-linux-arm64.tar",
//	              "sha256": "0f3a...",
//	              "gz": { "url": "https://github.com/.../fitness-check-gofmt-v1.2.0-linux-arm64.tar.gz", "sha256": "9c1d..." }
//	            }
//	          }
//	        }
//	      }
//	    }
//	  }
//	}
type releaseIndex struct {
	// Format rises only for a change that breaks a reader.
	Format int `json:"format"`
	// Repository is the repo whose releases the index lists.
	Repository string `json:"repository"`
	// Checks keys each check by its folder name without fitness-check-.
	Checks map[string]indexCheck `json:"checks"`
}

// indexCheck is one check's entry in the release index.
type indexCheck struct {
	// Latest is the check's newest version.
	Latest string `json:"latest"`
	// Majors names each major's newest version that released on its own. It is
	// empty for a check only bundles ever held.
	Majors map[string]string `json:"majors"`
	// Versions holds only the versions Majors names, so an older exact pin
	// installs from its own tag.
	Versions map[string]indexVersion `json:"versions"`
}

// indexVersion is one released version of a check. An installer takes
// Artifacts[<os>-<arch>] and checks the download against its SHA256.
type indexVersion struct {
	// Tag is the release that holds the version's artifacts.
	Tag string `json:"tag"`
	// Files, Exclude, Needs and Requires copy fitness-runner's checkkit.Describe
	// from the version's describe line. An engine fetches only the
	// checks a run reaches, and every file reaches a version without them.
	Files    json.RawMessage `json:"files"`
	Exclude  json.RawMessage `json:"exclude"`
	Needs    json.RawMessage `json:"needs"`
	Requires json.RawMessage `json:"requires"`
	// Artifacts keys a tar of the one program by <os>-<arch>, for linux and
	// darwin on amd64 and arm64.
	Artifacts map[string]indexArtifact `json:"artifacts"`
}

// indexArtifact is one download and its checksum.
type indexArtifact struct {
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
	// Gz is the tar's gzip, with its own URL and SHA256, which an installer
	// may fetch instead.
	Gz *indexArtifact `json:"gz,omitempty"`
}

// readIndex reads the check names from the releaseIndex of the checks repo
// FITNESS_CHECKS_REPO names, with `gh release download`.
func (g *github) readIndex() error {
	out, err := g.gh("release", "download", "fitness-check-index", "--repo", sources.ChecksRepo(), "--pattern", "index.json", "--output", "-")
	if err != nil {
		return err
	}
	var index releaseIndex
	if err := json.Unmarshal([]byte(out), &index); err != nil {
		return g.halt(fmt.Errorf("the check index is no JSON: %w", err))
	}
	g.names = map[string]bool{}
	for name := range index.Checks {
		g.names[name] = true
	}
	return nil
}

// gh runs gh with args. Any failure to reach GitHub stops every later
// question.
func (g *github) gh(args ...string) (string, error) {
	if err := g.ready(); err != nil {
		return "", err
	}
	o := checkkit.Exec(exec.CommandContext(g.ctx, "gh", args...))
	err := checkkit.GHErr(g.ctx, o)
	if err == nil {
		return o.Stdout, nil
	}
	first, _, _ := strings.Cut(strings.TrimSpace(o.Stderr), "\n")
	return "", g.halt(fmt.Errorf("gh %s: %s", args[0], firstOf(first, err)))
}

// ready is the reason nothing is asked: an earlier failure, or the
// runner finding GitHub unreachable.
func (g *github) ready() error {
	if note := checkkit.Offline("the check lookup"); g.stop == nil && note != "" {
		g.stop = errors.New(note)
	}
	return g.stop
}

// halt keeps err as the reason nothing more is asked, and returns it.
func (g *github) halt(err error) error {
	if g.stop == nil {
		g.stop = err
	}
	return g.stop
}

// firstOf is text, or the error when gh printed nothing.
func firstOf(text string, err error) string {
	if text != "" {
		return text
	}
	return err.Error()
}
