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
// event; a `--pr` in another form errs.
func prFrom(args []string) (pull, bool, error) {
	if i := slices.Index(args, "--pr"); i >= 0 && i+1 < len(args) {
		return flagPR(args[i+1])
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

// comment is one inline review comment as GitHub lists it.
type comment struct {
	ID           int64  `json:"id"`
	InReplyTo    int64  `json:"in_reply_to_id"`
	Body         string `json:"body"`
	Path         string `json:"path"`
	Line         int    `json:"line"`
	OriginalLine int    `json:"original_line"`
	URL          string `json:"html_url"`
}

// thread is a review bug: the comment that names it and the replies to it.
type thread struct {
	comment
	Replies []string
}

// where is the file and line the bug was named on.
func (t thread) where() string {
	return fmt.Sprintf("%s:%d", t.Path, cmp.Or(t.Line, t.OriginalLine))
}

// reviewComments lists every inline review comment on pr, one JSON object a
// line as `gh api --paginate --jq` prints them.
func reviewComments(pr pull) ([]comment, error) {
	cmd := exec.Command("gh", "api", "--paginate", fmt.Sprintf("repos/%s/pulls/%d/comments", pr.Repo, pr.Number),
		"--jq", ".[] | {id, in_reply_to_id, body, path, line, original_line, html_url}")
	out := checkkit.Exec(cmd)
	if err := out.EnvErr("gh api"); err != nil {
		return nil, err
	}
	if out.Code != 0 {
		return nil, checkkit.Internal(fmt.Errorf("gh could not list the review comments of %s#%d: %s", pr.Repo, pr.Number, strings.TrimSpace(out.Stderr)))
	}
	var comments []comment
	scan := bufio.NewScanner(strings.NewReader(out.Stdout))
	scan.Buffer(nil, 1<<24)
	for scan.Scan() {
		var c comment
		if err := json.Unmarshal(scan.Bytes(), &c); err != nil {
			return nil, checkkit.Internal(fmt.Errorf("gh listed a review comment that is not JSON: %w", err))
		}
		comments = append(comments, c)
	}
	return comments, nil
}

// reviewBugs gathers each comment that carries Marker with its replies, in
// the order GitHub lists them.
func reviewBugs(comments []comment) []thread {
	var bugs []thread
	for _, c := range comments {
		if c.InReplyTo == 0 && strings.Contains(c.Body, Marker) {
			bugs = append(bugs, thread{comment: c, Replies: repliesTo(c.ID, comments)})
		}
	}
	return bugs
}

// repliesTo are the bodies of the comments that reply to comment id.
func repliesTo(id int64, comments []comment) []string {
	var replies []string
	for _, c := range comments {
		if c.InReplyTo == id {
			replies = append(replies, c.Body)
		}
	}
	return replies
}

// notABugLine is a reply line that clears a bug: `Not a bug:` and a reason
// of at least two words.
var notABugLine = regexp.MustCompile(`(?im)^\s*not a bug:\s*\S+\s+\S+`)

// notABug reports whether some reply marks the bug as not a bug, with a reason.
func notABug(replies []string) bool {
	return slices.ContainsFunc(replies, notABugLine.MatchString)
}

// testName is a Go test function's name.
var testName = regexp.MustCompile(`\bTest[A-Z0-9_]\w*`)

// testNames are the distinct Go tests the replies name, in order.
func testNames(replies []string) []string {
	var names []string
	for _, r := range replies {
		for _, n := range testName.FindAllString(r, -1) {
			if !slices.Contains(names, n) {
				names = append(names, n)
			}
		}
	}
	return names
}
