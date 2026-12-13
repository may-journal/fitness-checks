package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

// indexRepo publishes the release index that names every registered check.
const indexRepo = "may-journal/fitness-checks"

// planURL is a GitHub issue URL; groups 1 to 3 are owner, repo and number.
var planURL = regexp.MustCompile(`^https://github\.com/([\w.-]+)/([\w.-]+)/issues/(\d+)$`)

// planState is what GitHub says about a linked Plan.
type planState int

const (
	planOpen planState = iota
	planClosed
	planMissing
)

// github answers which checks are registered and which Plans are open,
// asking `gh` once per question however many lines share it. It runs as
// `gh`'s login or GH_TOKEN.
type github struct {
	ctx  context.Context
	root string
	// names holds the registered checks once the index is read.
	names map[string]bool
	// plans holds each Plan URL's state once read.
	plans map[string]planState
	// stop is the first failure to reach GitHub, after which nothing is
	// asked and tags are left unverified.
	stop error
}

func newGitHub(ctx context.Context, root string) *github {
	return &github{ctx: ctx, root: root, plans: map[string]planState{}}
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

// readIndex reads the check names from the release index, with
// `gh release download`.
func (g *github) readIndex() error {
	out, err := g.gh("release", "download", "fitness-check-index", "--repo", indexRepo, "--pattern", "index.json", "--output", "-")
	if err != nil {
		return err
	}
	var index struct {
		Checks map[string]json.RawMessage `json:"checks"`
	}
	if err := json.Unmarshal([]byte(out), &index); err != nil {
		return g.halt(fmt.Errorf("the check index is no JSON: %w", err))
	}
	g.names = map[string]bool{}
	for name := range index.Checks {
		g.names[name] = true
	}
	return nil
}

// plan reads whether the issue at url is open, closed or missing.
func (g *github) plan(url string) (planState, error) {
	if s, ok := g.plans[url]; ok {
		return s, nil
	}
	state, err := g.askPlan(url)
	if err == nil {
		g.plans[url] = state
	}
	return state, err
}

// askPlan asks GitHub for the state of the issue at url, with `gh api`. A 404 means a
// missing Plan only when its repo reads, as missing judges.
func (g *github) askPlan(url string) (planState, error) {
	m := planURL.FindStringSubmatch(url)
	out, err := g.gh("api", fmt.Sprintf("repos/%s/%s/issues/%s", m[1], m[2], m[3]), "--jq", ".state")
	if err != nil && notFound(err) {
		return g.missing(m[1] + "/" + m[2])
	}
	if err != nil {
		return 0, err
	}
	if strings.TrimSpace(out) == "open" {
		return planOpen, nil
	}
	return planClosed, nil
}

// missing is the state of a Plan that answered 404. GitHub also answers 404
// for a private repo the token cannot see, so an unreadable repo is unverified.
func (g *github) missing(repo string) (planState, error) {
	if _, err := g.gh("api", "repos/"+repo, "--jq", ".full_name"); err != nil {
		return 0, fmt.Errorf("cannot read %s, so its Plans were not verified: %w", repo, err)
	}
	return planMissing, nil
}

// notFound reports whether err is GitHub's 404.
func notFound(err error) bool {
	return strings.Contains(err.Error(), "HTTP 404")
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
	return "", g.failed(args[0], o.Stderr, err)
}

// ready is the reason nothing is asked: an earlier failure, or the
// runner finding GitHub unreachable.
func (g *github) ready() error {
	if note := checkkit.Offline("the check and Plan lookups"); g.stop == nil && note != "" {
		g.stop = errors.New(note)
	}
	return g.stop
}

// failed is the error for a gh run that failed. A 404 from the API names
// that one question; anything else stops every later one.
func (g *github) failed(sub, stderr string, err error) error {
	first, _, _ := strings.Cut(strings.TrimSpace(stderr), "\n")
	if sub == "api" && strings.Contains(first, "HTTP 404") {
		return errors.New(first)
	}
	return g.halt(fmt.Errorf("gh %s: %s", sub, firstOf(first, err)))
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
