package main

import (
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/may-journal/fitness-checks/internal/describe"
	"github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-checks/internal/requirement"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
	"github.com/may-journal/fitness-runner/go/pkg/lang/langs"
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
const fix = "add or change a test that fails without the fix, which `go test` or `" + requirement.TestCommandKey + "` runs, or write `No failing test: <reason>` in the PR description"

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
	f, err := judge(root, d.Base)
	return verdict(pr, f), err
}

// judged reports whether the check judges the PR: a fix that does not opt out.
func (d details) judged() bool {
	return fixTitle.MatchString(d.Title) && !optOut.MatchString(d.Body)
}

// finding is why a fix PR's tests do not prove it, or where a fix the check
// cannot run here gets judged. Both are "" when the tests prove it.
type finding struct{ why, elsewhere string }

// verdict passes a proven fix PR and fails one with why. A fix judged
// elsewhere gets info naming where.
func verdict(pr pull, f finding) checkkit.Result {
	switch {
	case f.elsewhere != "":
		return checkkit.Info(1, fmt.Sprintf("fix PR %s#%d %s", pr.Repo, pr.Number, f.elsewhere))
	case f.why == "":
		return checkkit.Pass(1)
	}
	return checkkit.Fail(1, fmt.Sprintf("fix PR %s#%d %s; %s", pr.Repo, pr.Number, f.why, fix))
}

// prResult fails on a mistyped --pr, and passes a run with no PR.
func prResult(err error) checkkit.Result {
	if err != nil {
		return checkkit.Fail(0, err.Error())
	}
	return checkkit.Pass(0)
}

// judge says what the check makes of the PR's tests.
func judge(root, target string) (finding, error) {
	b, err := newBase(root, target)
	if err != nil {
		return finding{}, err
	}
	defer b.close()
	goTests, err := b.goTests()
	if err != nil {
		return finding{}, err
	}
	suite, written, err := b.suiteTests()
	if err != nil {
		return finding{}, err
	}
	return b.proves(goTests, suite, written)
}

// noLanguage says the check finds no language whose tests it reads.
const noLanguage = "is in a repo in no language whose tests the check reads: Go, Swift, JavaScript, TypeScript or Java"

// proves finds nothing when every changed test passes on the head and one
// fails on the base commit, else why not. Go runs each test alone; the
// repo's test command runs the rest, where requirement-tests runs it.
func (b *base) proves(goTests, suite []test, written bool) (finding, error) {
	if why := nothingToRun(goTests, suite, written); why != "" {
		return finding{why: why}, nil
	}
	r, why, err := b.runner(goTests, suite)
	if why != "" || err != nil {
		return finding{why: why}, err
	}
	if where := elsewhere(suite); where != "" {
		return finding{elsewhere: where}, nil
	}
	why, err = r.judge()
	return finding{why: why}, err
}

// elsewhere says where a fix whose Swift app tests cannot run here gets
// judged, or "" when they can. They run only where requirement-tests runs
// the suite.
func elsewhere(suite []test) string {
	why := requirement.TestsSkipped()
	swift := slices.DeleteFunc(slices.Clone(suite), func(t test) bool { return t.module != langs.Swift.Name })
	if why == "" || len(swift) == 0 {
		return ""
	}
	return fmt.Sprintf("changes Swift app tests %s, which run only where requirement tests run (here %s); the pre-push hook or a self-hosted fitness runner judges the fix", named(swift), why)
}

// nothingToRun says why the PR has no test the check can run, or "".
func nothingToRun(goTests, suite []test, written bool) string {
	switch {
	case len(goTests) == 0 && !written:
		return noLanguage
	case len(goTests)+len(suite) == 0:
		return "adds or changes no test"
	}
	return ""
}

// runner readies the runs of the tests, with the repo's test command when
// a suite test needs it. It says why when the repo sets none.
func (b *base) runner(goTests, suite []test) (runs, string, error) {
	r := runs{base: b, goTests: goTests, suite: suite}
	if len(suite) == 0 {
		return r, "", nil
	}
	command, err := requirement.TestCommand(b.root)
	if err != nil || command == "" {
		return r, fmt.Sprintf("changes %s, but the repo sets no `%s` to run it", named(suite), requirement.TestCommandKey), err
	}
	r.command = command
	return r, "", nil
}

// named lists tests by label and file, as `0001.1` in sum.test.js.
func named(tests []test) string {
	names := make([]string, 0, len(tests))
	for _, t := range tests {
		names = append(names, fmt.Sprintf("`%s` in %s", t.label, t.file.path))
	}
	return strings.Join(names, ", ")
}

// runs runs a PR's changed tests: Go's each alone, the rest with the
// repo's test command.
type runs struct {
	*base
	command        string
	goTests, suite []test
}

// judge is "" when every test passes on the head and one fails on the base
// commit, else why not.
func (r runs) judge() (string, error) {
	why, err := r.passHere()
	if why != "" || err != nil {
		return why, err
	}
	return r.oneFailsThere()
}

// passHere is "" when every test passes on the PR's head, else which does not.
func (r runs) passHere() (string, error) {
	ends, err := r.endsIn(r.root)
	for _, t := range slices.Concat(r.goTests, r.suite) {
		if err != nil || ends[t.key()] != passed {
			return fmt.Sprintf("changes `%s` in %s, which %s on this branch", t.label, t.file.path, ends[t.key()]), err
		}
	}
	return "", nil
}

// endsIn runs every test in tree and says how each ended, by label.
func (r runs) endsIn(tree string) (map[string]string, error) {
	ends := map[string]string{}
	for _, t := range r.goTests {
		ended, err := runGo(tree, t)
		if err != nil {
			return nil, err
		}
		ends[t.key()] = ended
	}
	if len(r.suite) == 0 {
		return ends, nil
	}
	suite, err := runSuite(tree, r.command, r.suite)
	maps.Copy(ends, suite)
	return ends, err
}

// oneFailsThere is "" when one of the tests fails on the base commit, else
// how each ended there.
func (r runs) oneFailsThere() (string, error) {
	ends := map[string]string{}
	err := r.goThere(ends)
	if err == nil && !anyFailed(ends) {
		err = r.suiteThere(ends)
	}
	if err != nil || anyFailed(ends) {
		return "", err
	}
	return fmt.Sprintf("has no test that fails on base commit %.7s: %s", r.merge, r.ended(ends)), nil
}

// anyFailed reports whether a test in ends failed.
func anyFailed(ends map[string]string) bool {
	return slices.Contains(slices.Collect(maps.Values(ends)), failed)
}

// goThere runs each Go test on the base commit alone, over every test file
// the PR changes in its folder. It adds how each ended to ends and stops at
// the first that fails.
func (r runs) goThere(ends map[string]string) error {
	for _, t := range r.goTests {
		files, err := r.diff(":(glob)" + path.Join(path.Dir(t.file.path), "*_test.go"))
		if err != nil {
			return err
		}
		err = r.inBase(files, func(tree string) (err error) {
			ends[t.key()], err = runGo(tree, t)
			return err
		})
		if err != nil || ends[t.key()] == failed {
			return err
		}
	}
	return nil
}

// suiteThere runs the suite on the base commit with every changed suite
// file laid over it, adding how each test ended to ends.
func (r runs) suiteThere(ends map[string]string) error {
	if len(r.suite) == 0 {
		return nil
	}
	var files []rename
	for _, t := range r.suite {
		if !slices.Contains(files, t.file) {
			files = append(files, t.file)
		}
	}
	return r.inBase(files, func(tree string) error {
		suite, err := runSuite(tree, r.command, r.suite)
		maps.Copy(ends, suite)
		return err
	})
}

// ended lists how each test ended, in the order the tests run.
func (r runs) ended(ends map[string]string) string {
	all := slices.Concat(r.goTests, r.suite)
	out := make([]string, 0, len(all))
	for _, t := range all {
		out = append(out, fmt.Sprintf("`%s` %s", t.label, ends[t.key()]))
	}
	return strings.Join(out, ", ")
}
