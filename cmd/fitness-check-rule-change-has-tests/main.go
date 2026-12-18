package main

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/may-journal/fitness-checks/internal/config"
	"github.com/may-journal/fitness-checks/internal/describe"
	"github.com/may-journal/fitness-checks/internal/git"
	"github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

// main judges the merge and sync rules a branch changes against the branch
// it merges into.
func main() {
	d := describe.RepoCheck("rule-change-has-tests")
	d.Requires = append(d.Requires, checkkit.RequiresHistory)
	program.Configured(docSource, config.Keys(defaults, configSource), checkkit.Check{Describe: d, Run: run})
}

// run fails each rule the branch changes in a rule file that no test the
// branch adds or changes names.
func run(root string, _ []string) (checkkit.Result, error) {
	files, err := ruleFiles(root)
	if err != nil {
		return checkkit.Fail(0, err.Error()), nil
	}
	d, err := branchDiff(root)
	if err != nil {
		return checkkit.Result{}, err
	}
	rules := d.rules(root, files)
	return checkkit.Found(len(rules), errorLine, untested(rules, d.testLines)...), nil
}

// errorLine is how a finding reads in the error list.
func errorLine(f checkkit.Finding) string {
	return fmt.Sprintf("%s:%d: %s; %s", f.File, f.Line, f.Message, f.Fix)
}

// untested finds each rule that no line the branch adds to a test names.
func untested(rules []rule, testLines string) []checkkit.Finding {
	var found []checkkit.Finding
	for _, r := range rules {
		if !names(testLines, r.name) {
			found = append(found, checkkit.Finding{File: r.file, Line: r.line, Rule: "untested-rule",
				Message: fmt.Sprintf("rule `%s` changed, but no test this branch adds or changes names it", r.name),
				Fix:     fmt.Sprintf("add or change a unit test that calls `%s`", r.name)})
		}
	}
	return found
}

// rules are the rules the branch changes in the files rule files match,
// sorted by file.
func (d diff) rules(root string, ruleFiles *regexp.Regexp) []rule {
	var rules []rule
	for _, file := range slices.Sorted(maps.Keys(d.changed)) {
		if ruleFiles.MatchString(file) && !testFile.MatchString(file) {
			src, _ := os.ReadFile(filepath.Join(root, file))
			rules = append(rules, changedRules(file, string(src), d.changed[file])...)
		}
	}
	return rules
}

// ruleFiles joins the repo's rule file patterns, or the default, into one.
func ruleFiles(root string) (*regexp.Regexp, error) {
	c := defaults
	if err := config.Read(root, &c); err != nil {
		return nil, err
	}
	joined := "(" + strings.Join(c.RuleChangeHasTests.Files, ")|(") + ")"
	re, err := regexp.Compile(joined)
	if err != nil {
		return nil, fmt.Errorf("ruleChangeHasTests.files in %s holds a pattern that does not compile: %w", config.FileName, err)
	}
	return re, nil
}

// diff is what the branch changes since it left the branch it merges into.
type diff struct {
	// changed maps each changed file to its changed lines in the branch.
	changed map[string][]int
	// testLines are the lines the branch adds to test files, joined.
	testLines string
}

// hunk reads the new side of a zero-context hunk header: its start and size.
var hunk = regexp.MustCompile(`^@@ -\d+(?:,\d+)? \+(\d+)(?:,(\d+))? @@`)

// branchDiff diffs the branch from its merge base with the branch a pull
// request targets, main unless GitHub Actions names another.
func branchDiff(root string) (diff, error) {
	target := "origin/" + cmp.Or(os.Getenv("GITHUB_BASE_REF"), "main")
	base, err := git.Output(root, "merge-base", "HEAD", target)
	if err != nil {
		return diff{}, err
	}
	out, err := git.Output(root, "diff", "-U0", "--no-color", "--no-ext-diff", strings.TrimSpace(base), "HEAD")
	if err != nil {
		return diff{}, err
	}
	return parseDiff(out), nil
}

// parseDiff reads a zero-context diff. A pure deletion counts as a change
// on the line it leaves behind, so the rule that lost lines counts too.
func parseDiff(out string) diff {
	d := diff{changed: map[string][]int{}}
	var file string
	var tests strings.Builder
	for _, line := range strings.Split(out, "\n") {
		switch {
		case strings.HasPrefix(line, "+++ "):
			file = strings.TrimPrefix(strings.TrimPrefix(line, "+++ "), "b/")
		case hunk.MatchString(line):
			d.changed[file] = append(d.changed[file], hunkLines(line)...)
		case addedTest(file, line):
			tests.WriteString(line[1:] + "\n")
		}
	}
	d.testLines = tests.String()
	return d
}

// addedTest reports whether a diff line adds a line to a test file.
func addedTest(file, line string) bool {
	return strings.HasPrefix(line, "+") && testFile.MatchString(file)
}

// hunkLines are the branch's lines a hunk header covers, or the one line a
// deletion leaves behind.
func hunkLines(header string) []int {
	m := hunk.FindStringSubmatch(header)
	start, _ := strconv.Atoi(m[1])
	size := 1
	if m[2] != "" {
		size, _ = strconv.Atoi(m[2])
	}
	if size == 0 {
		return []int{max(start, 1)}
	}
	lines := make([]int, size)
	for i := range lines {
		lines[i] = start + i
	}
	return lines
}
