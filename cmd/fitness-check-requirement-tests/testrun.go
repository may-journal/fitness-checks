package main

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"

	"github.com/may-journal/fitness-checks/internal/config"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

// failureLine matches the output lines that explain a failed requirement test.
// It covers a Swift Testing issue, a Go or XCTest failure, a compile error and the build tools' verdicts.
var failureLine = regexp.MustCompile(`✘ Test .* recorded an issue|^--- FAIL|^FAIL\b|^panic:|\.(swift|go|java):[0-9]+(:[0-9]+)?: error:|\*\* (BUILD|TEST) FAILED|Test Case .* failed`)

// fileConfig is the part of .fitnessrc.json this check reads. The key sits
// under requirements, whose check lists it in its --describe.
type fileConfig struct {
	// Requirements holds the requirements check's keys.
	Requirements struct {
		// TestCommand is the shell command that runs the repo's requirement tests.
		TestCommand string `json:"testCommand"`
	} `json:"requirements"`
}

// testCommand resolves requirements.testCommand, empty when the repo names none.
func testCommand(root string) (string, error) {
	var c fileConfig
	if err := config.Read(root, &c); err != nil {
		return "", err
	}
	return strings.TrimSpace(c.Requirements.TestCommand), nil
}

// testsSkipped says why the test command may not run here, or "" when it may.
// Actions has no machine that can run the app, and the commit hook would wait on the suite for every commit.
func testsSkipped() string {
	switch {
	case os.Getenv("GITHUB_ACTIONS") == "true":
		return "GitHub Actions cannot run the app"
	case os.Getenv("FITNESS_INTERNAL_HOOK") == "pre-commit":
		return "the commit hook leaves the suite to a push"
	}
	return ""
}

// runTests runs the repo's test command.
// A skip notes in info why the command did not run.
func runTests(root string) (errs, notes []string, err error) {
	command, err := testCommand(root)
	if err != nil || command == "" {
		return nil, nil, err
	}
	if why := testsSkipped(); why != "" {
		return nil, []string{fmt.Sprintf("requirement tests did not run (%s): %s", why, command)}, nil
	}
	errs, err = execTests(root, command)
	return errs, nil, err
}

// execTests runs command from root and returns each failure line it prints.
// A failing command that names no failure is no verdict.
func execTests(root, command string) ([]string, error) {
	cmd := exec.Command("sh", "-c", command)
	cmd.Dir = root
	out := checkkit.ExecCombined(cmd)
	if envErr := out.EnvErr(command); envErr != nil {
		return nil, envErr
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
