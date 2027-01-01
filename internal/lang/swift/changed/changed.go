// Package changed picks the requirement tests that changed Swift files need.
//
// A changed test file needs its own tests. A changed app file needs the tests
// of the acceptances whose Storybook pages draw one of its types. When no page
// does, the coverage map names its tests, or else the nearest files that use it
// stand in for it. A commit runs only the closest of them.
package changed

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/may-journal/fitness-checks/internal/lang/swift/storybook"
	"github.com/may-journal/fitness-checks/internal/requirement"
	"github.com/may-journal/fitness-runner/go/pkg/comments"
	"github.com/may-journal/fitness-runner/go/pkg/lang/swift"
	"github.com/may-journal/fitness-runner/go/pkg/walkfs"
)

// Run is one command and the tests it runs, by the names xcodebuild takes.
type Run struct {
	Command string
	Tests   []string
}

// Choice is the tests that a set of changed files needs.
type Choice struct {
	Runs []Run
	// Files are the changed Swift files, without deleted ones.
	Files []string
	// Untested are those of Files that no test covers.
	Untested []string
	// Needed counts the tests that cover Files, and Left those not in Runs.
	Needed, Left int
}

// Choose picks the tests that the changed paths under root need, among those
// in folders.
func Choose(root string, folders []requirement.TestFolders, changed []string) (Choice, error) {
	c := Choice{Files: present(root, changed)}
	if len(c.Files) == 0 {
		return c, nil
	}
	r, err := read(root, folders, c.Files)
	if err != nil {
		return c, err
	}
	picks, untested := r.chooseAll(c.Files)
	run := closest(picks)
	c.Needed, c.Left, c.Untested = len(picks), len(picks)-len(run), untested
	c.Runs = runs(folders, run)
	return c, nil
}

// present keeps the Swift files of changed that are still there.
func present(root string, changed []string) []string {
	var out []string
	for _, file := range changed {
		if !strings.HasSuffix(file, swift.Ext) {
			continue
		}
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(file))); err == nil {
			out = append(out, file)
		}
	}
	return out
}

// repo is a repo's app code and its tests.
type repo struct {
	app app
	// covered is the coverage map, empty without one.
	covered coverage
	// tests holds the tests that each command can run.
	tests [][]test
}

// chooseAll picks the tests that changes to files need, and lists the files
// that none covers. A Storybook file needs none.
func (r repo) chooseAll(files []string) (picks near[pick], untested []string) {
	picks = near[pick]{}
	for _, file := range files {
		if !r.choose(file, picks) && !inStorybook(file) {
			untested = append(untested, file)
		}
	}
	return picks, untested
}

// choose adds the tests that a change to file needs to picks, by the first way
// that finds some. It reports whether there are any.
func (r repo) choose(file string, picks near[pick]) bool {
	if r.add(picks, func(t test) (closeness, bool) { return closeness{kind: own}, t.file == file }) {
		return true
	}
	// Pages come first, since the map names nearly every test for a shared file.
	// It saw each test run, so it beats the files nearby, which only share words.
	for _, find := range []func(string) near[string]{r.app.drawing, r.covered.running, r.app.drawingNear} {
		found := find(file)
		if r.add(picks, func(t test) (closeness, bool) { c, ok := found[t.acceptance]; return c, ok }) {
			return true
		}
	}
	return false
}

// add puts each test that covers picks out in picks, and reports whether there
// are any.
func (r repo) add(picks near[pick], covers func(test) (closeness, bool)) bool {
	found := false
	for i, tests := range r.tests {
		for _, t := range tests {
			if c, ok := covers(t); ok {
				picks.add(pick{command: i, test: t.name}, c)
				found = true
			}
		}
	}
	return found
}

// read reads every Swift file at root, and those of changed that git does not
// track yet.
func read(root string, folders []requirement.TestFolders, changed []string) (repo, error) {
	files := walkfs.FilesByExt(root, swift.Ext)
	files = append(files, changed...)
	slices.Sort(files)
	var appFiles []string
	views, app := map[string]string{}, map[string]text{}
	for _, file := range slices.Compact(files) {
		t, err := readText(root, file)
		if err != nil {
			return repo{}, err
		}
		if slices.ContainsFunc(folders, func(f requirement.TestFolders) bool { return inFolders(f, file) }) {
			views[file], _ = swift.Literals(t.code)
		} else {
			appFiles = append(appFiles, file)
			app[file] = t
		}
	}
	drawings, err := storybook.Drawings(root, appFiles)
	r := repo{app: readApp(app, drawings), covered: readCoverage(root)}
	for _, f := range folders {
		r.tests = append(r.tests, testsIn(f, views))
	}
	return r, err
}

func readText(root, file string) (text, error) {
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(file)))
	if err != nil {
		return text{}, err
	}
	code, err := comments.CodeFile(root, file)
	return text{raw: string(raw), code: string(code)}, err
}
