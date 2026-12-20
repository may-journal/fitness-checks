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
// It covers a Swift Testing issue, a Go or XCTest failure, a compile error and the build tools' verdicts.
var failureLine = regexp.MustCompile(`✘ Test .* recorded an issue|^--- FAIL|^FAIL\b|^panic:|\.(swift|go|java):[0-9]+(:[0-9]+)?: error:|\*\* (BUILD|TEST) FAILED|Test Case .* failed`)

// runTests runs the repo's test command.
// A skip notes in info why the command did not run.
func runTests(root string) (errs, notes []string, err error) {
	command, err := requirement.TestCommand(root)
	if err != nil || command == "" {
		return nil, nil, err
	}
	if why := requirement.TestsSkipped(); why != "" {
		return nil, []string{fmt.Sprintf("requirement tests did not run (%s): %s", why, command)}, nil
	}
	errs, err = execTests(root, command)
	return errs, nil, err
}

// execTests runs command from root and returns each failure line it prints.
// A failing command that names no failure is no verdict.
func execTests(root, command string) ([]string, error) {
	out, err := requirement.RunTests(root, command)
	if err != nil {
		return nil, err
	}
	if out.Code == 0 {
		return nil, nil
	}
	found := failedLines(out.Stdout)
	if len(found) == 0 {
		return nil, checkkit.NoVerdict(command, out.Code, out.Stdout)
	}
	return found, nil
}

// failedLines returns each distinct line of output that explains a failure, in order, trimmed and capped.
func failedLines(output string) []string {
	var found []string
	for _, l := range strings.Split(output, "\n") {
		l = strings.TrimSpace(l)
		if failureLine.MatchString(l) && !slices.Contains(found, l) {
			found = append(found, l)
		}
	}
	return found[:min(len(found), 40)]
}
