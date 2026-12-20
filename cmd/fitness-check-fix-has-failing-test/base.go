// cspell:ignore worktree

package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/may-journal/fitness-checks/internal/git"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
	"github.com/may-journal/fitness-runner/go/pkg/lang/node"
)

// base runs a PR's tests on the merge base with the branch the PR targets,
// the code before its fix.
type base struct {
	root, merge string
	// tree is the merge base's worktree, made the first time a test runs there.
	tree string
}

// newBase finds the merge base with target, the branch the PR merges into.
func newBase(root, target string) (*base, error) {
	merge, err := git.Output(root, "merge-base", "HEAD", "origin/"+target)
	if err != nil {
		return nil, err
	}
	return &base{root: root, merge: strings.TrimSpace(merge)}, nil
}

// rename is one test file the PR adds, changes or renames from old.
type rename struct{ old, path string }

// test is one test the PR adds or changes, and its file.
type test struct {
	// label names the test in a message: a Go test's name, or the
	// acceptance ID a test in another language carries.
	label string
	// name is the test as its runner names it in its output.
	name string
	// module names the language module that found a test outside Go.
	module string
	file   rename
}

// key tells tests apart in a run's results: two packages may each hold a
// test of one name.
func (t test) key() string {
	return t.file.path + "\x00" + t.name
}

// The ends of one test run.
const (
	passed  = "passed"
	failed  = "failed"
	skipped = "was skipped"
	absent  = "did not build or run"
)

// diff lists the files under paths the PR adds, changes or renames since the
// merge base, read NUL-separated so git quotes no path. The head is the
// working tree, where the tests run.
func (b *base) diff(paths ...string) ([]rename, error) {
	out, err := git.Output(b.root, append([]string{"diff", "-z", "--name-status", "-M", "--diff-filter=AMR", b.merge, "--"}, paths...)...)
	fields := strings.Split(strings.TrimSuffix(out, "\x00"), "\x00")
	var changes []rename
	for i := 0; i+1 < len(fields); i += 2 {
		c := rename{old: fields[i+1], path: fields[i+1]}
		if strings.HasPrefix(fields[i], "R") && i+2 < len(fields) {
			c.path = fields[i+2]
			i++
		}
		changes = append(changes, c)
	}
	return changes, err
}

// headSource is file as the PR leaves it.
func (b *base) headSource(file string) []byte {
	src, _ := os.ReadFile(filepath.Join(b.root, file))
	return src
}

// sourceAt reads file at the merge base, nil when it did not exist there.
func (b *base) sourceAt(file string) []byte {
	src, err := git.Output(b.root, "show", b.merge+":"+file)
	if err != nil {
		return nil
	}
	return []byte(src)
}

// inBase lays the PR's copy of each file over the merge base's worktree,
// with the testdata the PR changes beside it. It calls run there, then puts
// the worktree back.
func (b *base) inBase(files []rename, run func(tree string) error) error {
	tree, err := b.worktree()
	if err != nil {
		return err
	}
	defer func() {
		_, _ = git.Output(tree, "reset", "--hard", "--quiet")
		_, _ = git.Output(tree, "clean", "-fdq", "-e", "node_modules")
	}()
	for _, f := range files {
		if err := b.layOver(tree, f); err != nil {
			return err
		}
	}
	return run(tree)
}

// layOver puts the PR's copy of file, and of each testdata file the PR
// changes beside it, into tree.
func (b *base) layOver(tree string, file rename) error {
	fixtures, err := b.diff(filepath.Join(filepath.Dir(file.path), "testdata"))
	if err != nil {
		return err
	}
	errs := []error{b.overlay(tree, file)}
	for _, f := range fixtures {
		errs = append(errs, b.overlay(tree, f))
	}
	return checkkit.Internal(errors.Join(errs...))
}

// overlay puts the PR's copy of a changed test file into tree, dropping the
// copy a rename left behind.
func (b *base) overlay(tree string, c rename) error {
	_ = os.Remove(filepath.Join(tree, c.old))
	at := filepath.Join(tree, c.path)
	return errors.Join(os.MkdirAll(filepath.Dir(at), 0o755), os.WriteFile(at, b.headSource(c.path), 0o644))
}

// worktree is the merge base's worktree, made once, with the packages the
// repo installed.
func (b *base) worktree() (string, error) {
	if b.tree != "" {
		return b.tree, nil
	}
	dir, err := os.MkdirTemp("", "fix-has-failing-test-")
	if err != nil {
		return "", checkkit.Internal(err)
	}
	b.tree = filepath.Join(dir, "tree")
	if _, err = git.Output(b.root, "worktree", "add", "--detach", "--quiet", b.tree, b.merge); err != nil {
		return "", err
	}
	b.linkInstalled()
	return b.tree, nil
}

// linkInstalled links each node_modules folder beside a package.json into
// the worktree. Git leaves them out, and a script test there loads the
// packages it loads on the head.
func (b *base) linkInstalled() {
	for _, manifest := range node.Manifests(b.root) {
		installed := filepath.Join(b.root, filepath.Dir(manifest), "node_modules")
		if _, err := os.Stat(installed); err == nil {
			_ = os.Symlink(installed, filepath.Join(b.tree, filepath.Dir(manifest), "node_modules"))
		}
	}
}

// close removes the worktree it made.
func (b *base) close() {
	if b.tree != "" {
		_, _ = git.Output(b.root, "worktree", "remove", "--force", b.tree)
		_ = os.RemoveAll(filepath.Dir(b.tree))
	}
}
