package main

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/may-journal/fitness-checks/internal/requirement"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

// failureLine matches the output lines that explain a failed requirement test.
// It covers Swift Testing, XCTest, Xcode's own list, Go, a compile error and the build tools' verdicts.
var failureLine = regexp.MustCompile(`^Test .* recorded an issue|^-\[\w+ \S+\]$|^--- FAIL|^FAIL\b|^panic:|\.(swift|go|java):[0-9]+(:[0-9]+)?: error:|\*\* (BUILD|TEST)[A-Z ]* FAILED|Test Case .* failed`)

// mark matches the symbol before a Swift Testing result: a cross in a
// terminal, and a character of Apple's private planes in Xcode.
var mark = regexp.MustCompile(`^[\s\pC✘]+`)

// runTests runs the tests of the changed files for a commit or --changed, and
// the repo's whole test command otherwise.
func runTests(root string, args []string) (errs, notes []string, err error) {
	asked := slices.Contains(args, changedFlag)
	folders, errs, err := testFolders(root, asked)
	switch {
	case err != nil || len(errs) > 0:
		return errs, nil, err
	case len(folders) > 0 && changedOnly(asked):
		return runChanged(root, folders)
	}
	return runSuite(root)
}

// runSuite runs the repo's test command.
// A skip notes in info why the command did not run.
func runSuite(root string) (errs, notes []string, err error) {
	command, err := requirement.TestCommand(root)
	if err != nil || command == "" {
		return nil, nil, err
	}
	if why := requirement.TestsSkipped(); why != "" {
		return nil, []string{fmt.Sprintf("requirement tests did not run (%s): %s", why, command)}, nil
	}
	out, err := requirement.RunTests(root, command)
	if err != nil {
		return nil, nil, err
	}
	errs, err = failures(command, out)
	return errs, nil, err
}

// failures returns each failure line that command printed. A failing command
// that names no failure is no verdict.
func failures(command string, out checkkit.Outcome) ([]string, error) {
	if out.Code == 0 {
		return nil, nil
	}
	found := failedLines(out.Stdout)
	if len(found) == 0 {
		return nil, checkkit.NoVerdict(command, out.Code, out.Stdout)
	}
	return found, nil
}

// failedLines returns each distinct line of output that explains a failure, in order, without its mark and capped.
func failedLines(output string) []string {
	var found []string
	for _, l := range strings.Split(output, "\n") {
		l = strings.TrimSpace(mark.ReplaceAllString(l, ""))
		if failureLine.MatchString(l) && !slices.Contains(found, l) {
			found = append(found, l)
		}
	}
	return found[:min(len(found), 40)]
}
