package main

import (
	"fmt"
	"strings"

	"github.com/may-journal/fitness-checks/internal/describe"
	"github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

// main judges a pull request's review bugs. It runs tests on the base
// commit, which takes longer than the fast stage allows.
func main() {
	d := describe.RepoCheck("review-bug-has-test")
	d.Stage = checkkit.StageTests
	d.Requires = append(d.Requires, checkkit.RequiresHistory, checkkit.RequiresGitHub)
	program.Main(docSource, checkkit.Check{Describe: d, Run: run})
}

// Marker is the HTML comment a review step writes into an inline review
// comment that names a bug. A comment without it is no bug to this check.
const Marker = "<!-- fitness:review-bug -->"

// fix ends every failure with the two replies that clear a review bug. One
// names a Go test the PR adds or changes that fails on the base commit.
const fix = "reply naming the new or changed unit test that fails without the fix, or `Not a bug: <reason>`"

// run passes inert without a PR to look up. Otherwise each review bug must
// be cleared as not a bug, or be covered by a test that fails on the base.
func run(root string, args []string) (checkkit.Result, error) {
	pr, ok, err := prFrom(args)
	if err != nil || !ok {
		return prResult(err), nil
	}
	comments, err := reviewComments(pr)
	if err != nil {
		return checkkit.Result{}, err
	}
	bugs := reviewBugs(comments)
	errs, err := judgeAll(root, pr, bugs)
	if err != nil {
		return checkkit.Result{}, err
	}
	return result(len(bugs), errs), nil
}

// result fails on errs, and passes the bugs judged when there are none.
func result(bugs int, errs []string) checkkit.Result {
	if len(errs) == 0 {
		return checkkit.Pass(bugs)
	}
	return checkkit.Fail(bugs, errs...)
}

// prResult fails on a mistyped --pr, and passes a run with no PR.
func prResult(err error) checkkit.Result {
	if err != nil {
		return checkkit.Fail(0, err.Error())
	}
	return checkkit.Pass(0)
}

// judgeAll returns a failure for each bug no reply clears. It reads the PR
// and the base commit only when there is a bug to judge.
func judgeAll(root string, pr pull, bugs []thread) ([]string, error) {
	if len(bugs) == 0 {
		return nil, nil
	}
	d, err := prDetails(pr)
	if err != nil {
		return nil, err
	}
	b, err := newBase(root, d.Base)
	if err != nil {
		return nil, err
	}
	defer b.close()
	return failures(b, d.Author, bugs)
}

// failures judges each bug against the base b.
func failures(b *base, author string, bugs []thread) ([]string, error) {
	var errs []string
	for _, bug := range bugs {
		why, err := judge(b, author, bug)
		if err != nil {
			return nil, err
		}
		if why != "" {
			errs = append(errs, fmt.Sprintf("review bug at %s (%s) %s; %s", bug.where(), bug.URL, why, fix))
		}
	}
	return errs, nil
}

// judge says why bug blocks the PR, or "" when a reply clears it.
func judge(b *base, author string, bug thread) (string, error) {
	switch names := testNames(bug.Replies); {
	case notABug(bug.Replies, author):
		return "", nil
	case len(names) == 0:
		return "has no test", nil
	default:
		return anyCatches(b, b.commitFor(bug), names)
	}
}

// anyCatches is "" when one of the named tests catches the bug on commit,
// else why each does not.
func anyCatches(b *base, commit string, names []string) (string, error) {
	whys := make([]string, 0, len(names))
	for _, name := range names {
		why, err := b.catches(commit, name)
		if err != nil || why == "" {
			return "", err
		}
		whys = append(whys, why)
	}
	return strings.Join(whys, ", and "), nil
}
