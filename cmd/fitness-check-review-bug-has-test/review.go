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

// details are what GitHub says of the PR: who opened it, and the branch it
// merges into.
type details struct {
	Author string `json:"author"`
	Base   string `json:"base"`
}

// prDetails reads the PR's author and base branch.
func prDetails(pr pull) (details, error) {
	var d details
	err := ghLines(pr, fmt.Sprintf("repos/%s/pulls/%d", pr.Repo, pr.Number), "{author: .user.login, base: .base.ref}",
		func(line []byte) error { return json.Unmarshal(line, &d) })
	return d, err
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
	// Commit is the commit the comment was written on.
	Commit string `json:"original_commit_id"`
	// User is the login of the comment's author.
	User string `json:"user"`
}

// thread is a review bug: the comment that names it and the replies to it.
type thread struct {
	comment
	Replies []comment
}

// where is the file and line the bug was named on.
func (t thread) where() string {
	return fmt.Sprintf("%s:%d", t.Path, cmp.Or(t.Line, t.OriginalLine))
}

// reviewComments lists every inline review comment on pr.
func reviewComments(pr pull) ([]comment, error) {
	var comments []comment
	err := ghLines(pr, fmt.Sprintf("repos/%s/pulls/%d/comments", pr.Repo, pr.Number),
		".[] | {id, in_reply_to_id, body, path, line, original_line, html_url, original_commit_id, user: .user.login}",
		func(line []byte) error {
			var c comment
			err := json.Unmarshal(line, &c)
			comments = append(comments, c)
			return err
		})
	return comments, err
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

// repliesTo are the comments that reply to comment id.
func repliesTo(id int64, comments []comment) []comment {
	var replies []comment
	for _, c := range comments {
		if c.InReplyTo == id {
			replies = append(replies, c)
		}
	}
	return replies
}

// notABugLine is a reply line that clears a bug: `Not a bug:` and a reason
// of at least two words.
var notABugLine = regexp.MustCompile(`(?im)^\s*not a bug:\s*\S+\s+\S+`)

// notABug reports whether a reviewer, anyone but the PR's author, replied
// that the bug is not one and why.
func notABug(replies []comment, author string) bool {
	return slices.ContainsFunc(replies, func(c comment) bool {
		return c.User != author && notABugLine.MatchString(c.Body)
	})
}

// testName is a Go test function's name.
var testName = regexp.MustCompile(`\bTest[A-Z0-9_]\w*`)

// testNames are the distinct Go tests the replies name, in order.
func testNames(replies []comment) []string {
	var names []string
	for _, r := range replies {
		for _, n := range testName.FindAllString(r.Body, -1) {
			if !slices.Contains(names, n) {
				names = append(names, n)
			}
		}
	}
	return names
}
