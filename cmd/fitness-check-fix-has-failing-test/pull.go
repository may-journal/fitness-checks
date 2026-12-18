package main

import (
	"bufio"
	"cmp"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

// pull is the pull request the check judges.
type pull struct {
	Repo   string
	Number int
}

// prFlag reads `--pr owner/repo#N`.
var prFlag = regexp.MustCompile(`^([\w.-]+/[\w.-]+)#(\d+)$`)

// prFrom takes the PR from `--pr owner/repo#N`, else from the GitHub Actions
// event; a `--pr` in another form, or with no value, errs.
func prFrom(args []string) (pull, bool, error) {
	if i := slices.Index(args, "--pr"); i >= 0 {
		return flagPR(strings.Join(args[i+1:min(i+2, len(args))], ""))
	}
	if i := slices.IndexFunc(args, func(a string) bool { return strings.HasPrefix(a, "--pr=") }); i >= 0 {
		return flagPR(strings.TrimPrefix(args[i], "--pr="))
	}
	pr := eventPR()
	return pr, pr.Number > 0 && pr.Repo != "", nil
}

// flagPR reads the value of `--pr`.
func flagPR(raw string) (pull, bool, error) {
	m := prFlag.FindStringSubmatch(raw)
	if m == nil {
		return pull{}, false, fmt.Errorf("--pr %q names no pull request; write it as owner/repo#N", raw)
	}
	n, _ := strconv.Atoi(m[2])
	return pull{Repo: m[1], Number: n}, true, nil
}

// eventPR reads the pull request from the event file GitHub Actions names in
// GITHUB_EVENT_PATH, or none when there is no such event.
func eventPR() pull {
	var ev struct {
		Number int `json:"number"`
		PR     struct {
			Number int `json:"number"`
		} `json:"pull_request"`
		Repository struct {
			FullName string `json:"full_name"`
		} `json:"repository"`
	}
	raw, err := os.ReadFile(os.Getenv("GITHUB_EVENT_PATH"))
	if err != nil || json.Unmarshal(raw, &ev) != nil {
		return pull{}
	}
	return pull{Repo: cmp.Or(ev.Repository.FullName, os.Getenv("GITHUB_REPOSITORY")), Number: cmp.Or(ev.PR.Number, ev.Number)}
}

// details are what GitHub says of the PR: its title and description, and
// the branch it merges into.
type details struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	Base  string `json:"base"`
}

// prDetails reads the PR's title, description and base branch.
func prDetails(pr pull) (details, error) {
	var d details
	err := ghLines(pr, fmt.Sprintf("repos/%s/pulls/%d", pr.Repo, pr.Number), "{title, body: (.body // \"\"), base: .base.ref}",
		func(line []byte) error { return json.Unmarshal(line, &d) })
	return d, err
}

// ghLines reads path from the GitHub API through gh, and hands each line
// that the jq filter prints to each.
func ghLines(pr pull, path, jq string, each func(line []byte) error) error {
	out := checkkit.Exec(exec.Command("gh", "api", "--paginate", path, "--jq", jq))
	if err := out.EnvErr("gh api"); err != nil {
		return err
	}
	if out.Code != 0 {
		return checkkit.Internal(fmt.Errorf("gh could not read %s#%d from GitHub: %s", pr.Repo, pr.Number, strings.TrimSpace(out.Stderr)))
	}
	scan := bufio.NewScanner(strings.NewReader(out.Stdout))
	scan.Buffer(nil, 1<<24)
	for scan.Scan() {
		if err := each(scan.Bytes()); err != nil {
			return checkkit.Internal(fmt.Errorf("gh printed a line of %s that is not JSON: %w", path, err))
		}
	}
	return checkkit.Internal(scan.Err())
}
