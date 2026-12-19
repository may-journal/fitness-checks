package main

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/may-journal/fitness-checks/internal/config"
	"github.com/may-journal/fitness-checks/internal/describe"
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
// branch adds or changes calls.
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

// untested finds each rule that no line the branch adds to a test calls.
func untested(rules []rule, testLines string) []checkkit.Finding {
	var found []checkkit.Finding
	for _, r := range rules {
		if !calls(testLines, r.name) {
			found = append(found, checkkit.Finding{File: r.file, Line: r.line, Rule: "untested-rule",
				Message: fmt.Sprintf("rule `%s` changed, but no test this branch adds or changes calls it", r.name),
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
		if ruleFiles != nil && ruleFiles.MatchString(file) && !testFile.MatchString(file) {
			now, then := d.source(root, d.rev, file), d.source(root, d.base, file)
			rules = append(rules, changedRules(file, now, then, d.changed[file])...)
		}
	}
	return rules
}

// ruleFiles joins the repo's rule file patterns, or the default, into one.
// An empty list matches no file, so it is nil.
func ruleFiles(root string) (*regexp.Regexp, error) {
	c := defaults
	if err := config.Read(root, &c); err != nil {
		return nil, err
	}
	if len(c.RuleChangeHasTests.Files) == 0 {
		return nil, nil
	}
	joined := "(" + strings.Join(c.RuleChangeHasTests.Files, ")|(") + ")"
	re, err := regexp.Compile(joined)
	if err != nil {
		return nil, fmt.Errorf("ruleChangeHasTests.files in %s holds a pattern that does not compile: %w", config.FileName, err)
	}
	return re, nil
}
