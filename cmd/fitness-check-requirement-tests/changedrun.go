package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/may-journal/fitness-checks/internal/lang/swift/changed"
	"github.com/may-journal/fitness-checks/internal/requirement"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
	"github.com/may-journal/fitness-runner/go/pkg/gitx"
)

// changedFlag asks for the tests of the files that differ from the last commit.
const changedFlag = "--changed"

// untestedShown caps the files that a note names.
const untestedShown = 5

// changedOnly reports whether this run is for the changed files' tests: the
// commit hook's, or one that asked. Actions cannot run the app.
func changedOnly(asked bool) bool {
	return !requirement.InActions() && (asked || requirement.Committing())
}

// testFolders reads the repo's test folders, and names what keeps them from
// running a test. A run that asked for the changed files' tests needs some.
func testFolders(root string, asked bool) (folders []requirement.TestFolders, errs []string, err error) {
	folders, err = requirement.ReadTestFolders(root)
	if asked && err == nil && len(folders) == 0 {
		return nil, []string{changedFlag + " needs " + requirement.TestFoldersKey + " in .fitnessrc.json, which names the Swift test folders"}, nil
	}
	for i, f := range folders {
		entry := fmt.Sprintf(".fitnessrc.json - %s entry %d", requirement.TestFoldersKey, i+1)
		errs = append(errs, unusable(root, entry, f)...)
	}
	return folders, errs, err
}

// unusable names what one entry lacks to run a test.
func unusable(root, entry string, f requirement.TestFolders) []string {
	var errs []string
	if !strings.Contains(f.Command, "TESTS") || len(f.Folders) == 0 {
		errs = append(errs, entry+" needs folders and a command that runs the tests in $TESTS")
	}
	for _, folder := range f.Folders {
		if !isFolder(filepath.Join(root, filepath.FromSlash(folder))) {
			errs = append(errs, entry+" names "+folder+", which is no folder in this repo")
		}
	}
	return errs
}

func isFolder(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// changedFiles lists what the commit changes, or outside the commit hook what
// differs from the last commit.
func changedFiles(root string) ([]string, error) {
	if requirement.Committing() {
		return checkkit.DiffFiles(), nil
	}
	return gitx.Repo(root).Uncommitted()
}

// runChanged runs the tests that the changed files need. It notes the files
// it leaves to a push.
func runChanged(root string, folders []requirement.TestFolders) (errs, notes []string, err error) {
	files, err := changedFiles(root)
	if err != nil {
		return nil, nil, err
	}
	choice, err := changed.Choose(root, folders, files)
	if err != nil {
		return nil, nil, err
	}
	errs, err = runEach(root, choice.Runs)
	return errs, leftToPush(choice), err
}

// runEach runs one command after another, and stops at the first that fails.
func runEach(root string, runs []changed.Run) ([]string, error) {
	for _, run := range runs {
		fmt.Fprintf(os.Stderr, "tests the changed files need: %d, run by %s\n", len(run.Tests), run.Command)
		out, err := requirement.RunNamedTests(root, run.Command, run.Tests)
		if err != nil {
			return nil, err
		}
		if errs, err := failures(run.Command, out); err != nil || len(errs) > 0 {
			return errs, err
		}
	}
	return nil, nil
}

// leftToPush notes the changed files that no test here covers, or that no
// Swift file changed. It is nil when every file has a test.
func leftToPush(choice changed.Choice) []string {
	left := len(choice.Untested)
	switch {
	case len(choice.Files) == 0:
		return []string{"no Swift file changed, so no requirement test ran; a push runs them all"}
	case left == 0:
		return nil
	}
	named := strings.Join(choice.Untested[:min(left, untestedShown)], ", ")
	if left > untestedShown {
		named += fmt.Sprintf(" and %d more", left-untestedShown)
	}
	return []string{"no requirement test found for " + named + "; a push runs them all"}
}
