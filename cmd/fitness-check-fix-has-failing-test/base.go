// cspell:ignore worktree

package main

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/may-journal/fitness-checks/internal/git"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

// base runs a PR's tests on the merge base with the branch the PR targets,
// the code before its fix.
type base struct {
	root, merge string
	// tree is the merge base's worktree, made the first time a test runs there.
	tree string
	// changes are the Go test files the PR adds, changes or renames.
	changes []rename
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

// test is one Go test function the PR adds or changes, and its file.
type test struct{ name, file string }

// testFunc is a Go test function's name.
var testFunc = regexp.MustCompile(`^Test[A-Z0-9_]`)

// changedTests lists the Go tests the PR adds or changes since the merge base.
func (b *base) changedTests() ([]test, error) {
	lines, err := git.Lines(b.root, "diff", "--name-status", "-M", "--diff-filter=AMR", b.merge, "HEAD", "--", "*_test.go")
	if err != nil {
		return nil, err
	}
	var tests []test
	for _, line := range lines {
		fields := strings.Split(line, "\t")
		c := rename{old: fields[1], path: fields[len(fields)-1]}
		b.changes = append(b.changes, c)
		tests = append(tests, b.changedIn(c)...)
	}
	return tests, nil
}

// changedIn lists the tests in c whose source differs from the merge base's.
func (b *base) changedIn(c rename) []test {
	was, now := functions(c.old, b.sourceAt(c.old)), functions(c.path, b.headSource(c.path))
	var tests []test
	for _, name := range slices.Sorted(maps.Keys(now)) {
		if testFunc.MatchString(name) && was[name] != now[name] {
			tests = append(tests, test{name: name, file: c.path})
		}
	}
	return tests
}

// functions maps each top-level function in src to its source text.
// A file that is gone or does not parse has none.
func functions(file string, src []byte) map[string]string {
	parsed, err := parser.ParseFile(token.NewFileSet(), file, src, parser.SkipObjectResolution)
	funcs := map[string]string{}
	if err != nil {
		return funcs
	}
	for _, d := range parsed.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil {
			funcs[fn.Name.Name] = string(src[fn.Pos()-parsed.FileStart : fn.End()-parsed.FileStart])
		}
	}
	return funcs
}

// passHere is "" when every test passes on the PR's head, else which does not.
func (b *base) passHere(tests []test) (string, error) {
	for _, t := range tests {
		ended, err := runTest(filepath.Join(b.root, filepath.Dir(t.file)), t.name)
		if err != nil || ended != passed {
			return fmt.Sprintf("changes `%s` in %s, which does not pass on this branch", t.name, t.file), err
		}
	}
	return "", nil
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

// The ends of one test run.
const (
	passed = "passed"
	failed = "failed"
	absent = "did not build or run"
)

// runTest runs the Go test name in dir and says how it ended.
func runTest(dir, name string) (string, error) {
	cmd := exec.Command("go", "test", "-count=1", "-v", "-run", "^"+name+"$", ".")
	cmd.Dir = dir
	out := checkkit.ExecCombined(cmd)
	if err := out.EnvErr("go test"); err != nil {
		return "", err
	}
	switch {
	case strings.Contains(out.Stdout, "--- PASS: "+name+" "):
		return passed, nil
	case strings.Contains(out.Stdout, "--- FAIL: "+name+" "):
		return failed, nil
	}
	return absent, nil
}

// atBase runs t on the merge base, beside the PR's test files of its folder.
// It then puts the worktree back.
func (b *base) atBase(t test) (string, error) {
	tree, err := b.worktree()
	if err != nil {
		return "", err
	}
	defer func() {
		_, _ = git.Output(tree, "reset", "--hard", "--quiet")
		_, _ = git.Output(tree, "clean", "-fdq")
	}()
	dir := filepath.Dir(t.file)
	for _, c := range b.changes {
		if filepath.Dir(c.path) == dir {
			if err := b.overlay(tree, c); err != nil {
				return "", checkkit.Internal(err)
			}
		}
	}
	return runTest(filepath.Join(tree, dir), t.name)
}

// overlay puts the PR's copy of a changed test file into tree, dropping the
// copy a rename left behind.
func (b *base) overlay(tree string, c rename) error {
	_ = os.Remove(filepath.Join(tree, c.old))
	at := filepath.Join(tree, c.path)
	return errors.Join(os.MkdirAll(filepath.Dir(at), 0o755), os.WriteFile(at, b.headSource(c.path), 0o644))
}

// worktree is the merge base's worktree, made once.
func (b *base) worktree() (string, error) {
	if b.tree != "" {
		return b.tree, nil
	}
	dir, err := os.MkdirTemp("", "fix-has-failing-test-")
	if err != nil {
		return "", checkkit.Internal(err)
	}
	b.tree = filepath.Join(dir, "tree")
	_, err = git.Output(b.root, "worktree", "add", "--detach", "--quiet", b.tree, b.merge)
	return b.tree, err
}

// close removes the worktree it made.
func (b *base) close() {
	if b.tree != "" {
		_, _ = git.Output(b.root, "worktree", "remove", "--force", b.tree)
		_ = os.RemoveAll(filepath.Dir(b.tree))
	}
}
