// Package changed picks the requirement tests that changed Swift files need.
//
// A changed test file needs its own tests. A changed app file needs the tests
// of the acceptances whose Storybook pages draw one of its types. When no page
// does, the nearest files that use it stand in for it.
package changed

import (
	"maps"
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
	var chosen []set
	chosen, c.Untested = r.chooseAll(c.Files)
	for i, names := range chosen {
		if len(names) > 0 {
			c.Runs = append(c.Runs, Run{Command: folders[i].Command, Tests: slices.Sorted(maps.Keys(names))})
		}
	}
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
	// tests holds the tests that each command can run.
	tests [][]test
}

// chooseAll picks the tests that changes to files need, a set for each
// command, and lists the files that none covers. A Storybook file needs none.
func (r repo) chooseAll(files []string) (chosen []set, untested []string) {
	chosen = make([]set, len(r.tests))
	for _, file := range files {
		if !r.choose(file, chosen) && !inStorybook(file) {
			untested = append(untested, file)
		}
	}
	return chosen, untested
}

// choose adds the tests that a change to file needs to chosen, which holds a
// set for each command. It reports whether there are any.
func (r repo) choose(file string, chosen []set) bool {
	shown, found := r.app.shows(file), false
	for i, tests := range r.tests {
		for _, t := range tests {
			if t.file == file || shown[t.acceptance] {
				chosen[i] = chosen[i].with(t.name)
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
	r := repo{app: readApp(app, drawings)}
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
