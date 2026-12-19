package main

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/may-journal/fitness-checks/internal/describe"
	"github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

// main judges a fix pull request's tests. It runs them on the base commit,
// which takes longer than the fast stage allows.
func main() {
	d := describe.RepoCheck("fix-has-failing-test")
	d.Stage = checkkit.StageTests
	d.Requires = append(d.Requires, checkkit.RequiresHistory, checkkit.RequiresGitHub)
	program.Main(docSource, checkkit.Check{Describe: d, Run: run})
}

// fixTitle is the start of a fix PR's title in any case: `fix`, an optional
// scope and `!`, then a colon.
var fixTitle = regexp.MustCompile(`(?i)^fix *(\([^)]*\))? *!? *:`)

// optOut is a description line that excuses a fix PR from the test:
// `No failing test:` and a reason of at least two words.
var optOut = regexp.MustCompile(`(?im)^[ \t]*no failing test:[ \t]*\S+[ \t]+\S`)

// fix ends every failure with the two ways to clear it.
const fix = "add or change a Go test that fails without the fix, or write `No failing test: <reason>` in the PR description"

// run passes inert without a PR to look up, or for a PR that is no fix or
// opts out. Otherwise the PR's changed tests must pass here and one must
// fail on the base commit.
func run(root string, args []string) (checkkit.Result, error) {
	pr, ok, err := prFrom(args)
	if err != nil || !ok {
		return prResult(err), nil
	}
	d, err := prDetails(pr)
	if err != nil || !d.judged() {
		return checkkit.Pass(0), err
	}
	why, err := judge(root, d.Base)
	return verdict(pr, why), err
}

// judged reports whether the check judges the PR: a fix that does not opt out.
func (d details) judged() bool {
	return fixTitle.MatchString(d.Title) && !optOut.MatchString(d.Body)
}

// verdict passes the fix PR when why is "", else fails it with why.
func verdict(pr pull, why string) checkkit.Result {
	if why == "" {
		return checkkit.Pass(1)
	}
	return checkkit.Fail(1, fmt.Sprintf("fix PR %s#%d %s; %s", pr.Repo, pr.Number, why, fix))
}

// prResult fails on a mistyped --pr, and passes a run with no PR.
func prResult(err error) checkkit.Result {
	if err != nil {
		return checkkit.Fail(0, err.Error())
	}
	return checkkit.Pass(0)
}

// judge says why the PR's tests do not prove its fix, or "" when they do.
func judge(root, target string) (string, error) {
	b, err := newBase(root, target)
	if err != nil {
		return "", err
	}
	defer b.close()
	tests, err := b.changedTests()
	if err != nil || len(tests) == 0 {
		return "adds or changes no Go test", err
	}
	return b.proves(tests)
}

// proves is "" when every test passes on the head and one fails on the
// base commit, else why not.
func (b *base) proves(tests []test) (string, error) {
	if why, err := b.passHere(tests); why != "" || err != nil {
		return why, err
	}
	return b.oneFailsThere(tests)
}

// oneFailsThere is "" when one of tests fails on the base commit, else how
// each ended there.
func (b *base) oneFailsThere(tests []test) (string, error) {
	ends := make([]string, 0, len(tests))
	for _, t := range tests {
		ended, err := b.atBase(t)
		if err != nil || ended == failed {
			return "", err
		}
		ends = append(ends, fmt.Sprintf("`%s` %s", t.name, ended))
	}
	return fmt.Sprintf("has no test that fails on base commit %.7s: %s", b.merge, strings.Join(ends, ", ")), nil
}
