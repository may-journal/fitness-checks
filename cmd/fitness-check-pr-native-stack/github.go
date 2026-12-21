package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

// prRef is the pull request the check judges, with its title and, when the
// Actions event carries them, its branches.
type prRef struct {
	Repo   string
	Number int
	Title  string
	branches
}

// branches are the branch a PR merges into and its repo's default branch.
type branches struct {
	Base    string `json:"base"`
	Default string `json:"default"`
}

// prFlagRe reads `--pr owner/repo#N`.
var prFlagRe = regexp.MustCompile(`^([\w.-]+/[\w.-]+)#(\d+)$`)

// prFrom takes the PR and title from `--pr owner/repo#N` and `--title`,
// else from the GitHub Actions event; a `--pr` in another form errs. A `--pr`
// that names the event's PR keeps the event's branches.
func prFrom(args []string) (prRef, bool, error) {
	title := flagValue(args, "--title")
	pr, ok := eventPR()
	if raw := flagValue(args, "--pr"); raw != "" {
		m := prFlagRe.FindStringSubmatch(raw)
		if m == nil {
			return prRef{}, false, fmt.Errorf("--pr %q names no pull request; write it as owner/repo#N", raw)
		}
		n, _ := strconv.Atoi(m[2])
		named := prRef{Repo: m[1], Number: n, Title: title}
		if strings.EqualFold(named.Repo, pr.Repo) && named.Number == pr.Number {
			named.branches = pr.branches
		}
		return named, true, nil
	}
	pr.Title = cmp.Or(title, pr.Title)
	return pr, ok, nil
}

// eventPR reads the pull request number, title, branches and repository from
// the event file GitHub Actions names in GITHUB_EVENT_PATH.
func eventPR() (prRef, bool) {
	var ev struct {
		Number int `json:"number"`
		PR     struct {
			Number int    `json:"number"`
			Title  string `json:"title"`
			Base   struct {
				Ref string `json:"ref"`
			} `json:"base"`
		} `json:"pull_request"`
		Repository struct {
			FullName      string `json:"full_name"`
			DefaultBranch string `json:"default_branch"`
		} `json:"repository"`
	}
	raw, err := os.ReadFile(os.Getenv("GITHUB_EVENT_PATH"))
	if err != nil || json.Unmarshal(raw, &ev) != nil {
		return prRef{}, false
	}
	pr := prRef{
		Repo:     cmp.Or(ev.Repository.FullName, os.Getenv("GITHUB_REPOSITORY")),
		Number:   cmp.Or(ev.PR.Number, ev.Number),
		Title:    ev.PR.Title,
		branches: branches{Base: ev.PR.Base.Ref, Default: ev.Repository.DefaultBranch},
	}
	return pr, pr.Number > 0 && pr.Repo != ""
}

// branchesOf returns pr's branches. It asks GitHub unless the event names the
// default branch as base, since a rerun job replays an old base.
func branchesOf(pr prRef) (branches, error) {
	if pr.Base != "" && pr.Base == pr.Default {
		return pr.branches, nil
	}
	out, err := ghAPI(fmt.Sprintf("repos/%s/pulls/%d", pr.Repo, pr.Number),
		"--jq", "{base: .base.ref, default: .base.repo.default_branch}")
	if err != nil {
		return branches{}, err
	}
	return parseBranches(out)
}

// parseBranches reads the branches gh printed, both of which a PR has.
func parseBranches(out []byte) (branches, error) {
	var now branches
	if err := json.Unmarshal(out, &now); err != nil || now.Base == "" || now.Default == "" {
		return branches{}, fmt.Errorf("gh api answered %q, which names no base and default branch", bytes.TrimSpace(out))
	}
	return now, nil
}

// ghAPI runs `gh api` with args and returns what it prints.
func ghAPI(args ...string) ([]byte, error) {
	cmd := exec.Command("gh", append([]string{"api"}, args...)...)
	var out, errs bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errs
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("gh api: %w: %s", err, strings.TrimSpace(errs.String()))
	}
	return out.Bytes(), nil
}

// flagValue reads a flag given as `--name value` or `--name=value`.
func flagValue(args []string, name string) string {
	for i, a := range args {
		if v, ok := strings.CutPrefix(a, name+"="); ok {
			return v
		}
		if a == name && i+1 < len(args) {
			return args[i+1]
		}
	}
	return ""
}

// stack is one native stack as GitHub's stacks list gives it: its number,
// whether it is open, and its PR numbers, bottom first.
type stack struct {
	Number int   `json:"number"`
	Open   bool  `json:"open"`
	PRs    []int `json:"prs"`
}

// position is n's place in s counted from the bottom, or -1.
func (s *stack) position(n int) int {
	for i, p := range s.PRs {
		if p == n {
			return i
		}
	}
	return -1
}

// holding returns the open stack of two or more PRs that holds n, with n's
// place in it, or nil.
func holding(stacks []stack, n int) (*stack, int) {
	for i := range stacks {
		s := &stacks[i]
		if pos := s.position(n); s.Open && len(s.PRs) > 1 && pos >= 0 {
			return s, pos
		}
	}
	return nil, -1
}

// listStacks reads every native stack of repo from GitHub's REST
// `GET /repos/{owner}/{repo}/stacks`, one JSON object a line. Only that list
// says which stack holds a PR: the `stack` key on one PR reads null.
func listStacks(repo string) ([]stack, error) {
	out, err := ghAPI("--paginate", "repos/"+repo+"/stacks",
		"--jq", ".[] | {number, open, prs: [.pull_requests[].number]}")
	if err != nil {
		return nil, err
	}
	var stacks []stack
	dec := json.NewDecoder(bytes.NewReader(out))
	for dec.More() {
		var s stack
		if err := dec.Decode(&s); err != nil {
			return nil, fmt.Errorf("gh api answered %q: %w", bytes.TrimSpace(out), err)
		}
		stacks = append(stacks, s)
	}
	return stacks, nil
}

// linkedPRs lists the PR numbers of repo that text links: `#N`,
// `owner/repo#N` or a pull request URL. A link into another repo never
// counts, since a stack holds PRs of one repo.
func linkedPRs(text, repo string) []int {
	var nums []int
	for _, m := range prLinkRe.FindAllStringSubmatch(text, -1) {
		if other := cmp.Or(m[1], m[3]); other != "" && !strings.EqualFold(other, repo) {
			continue
		}
		if n, err := strconv.Atoi(cmp.Or(m[2], m[4])); err == nil {
			nums = append(nums, n)
		}
	}
	return nums
}

// prLinkRe finds a pull request URL (groups 1 and 2) or a `#N` reference
// with an optional owner/repo (groups 3 and 4).
var prLinkRe = regexp.MustCompile(`https://github\.com/([\w.-]+/[\w.-]+)/pull/(\d+)|(?:\b([\w.-]+/[\w.-]+))?#(\d+)\b`)
