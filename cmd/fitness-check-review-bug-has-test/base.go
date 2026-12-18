// cspell:ignore worktree

package main

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/may-journal/fitness-checks/internal/git"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

// base runs tests on the commits before a PR's fixes. Each is the commit a
// bug was named on, else the merge base with the branch the PR targets.
type base struct {
	root, merge string
	// trees maps a commit to its worktree, made the first time a test runs there.
	trees map[string]string
}

// newBase finds the merge base with target, the branch the PR merges into.
func newBase(root, target string) (*base, error) {
	merge, err := git.Output(root, "merge-base", "HEAD", "origin/"+target)
	if err != nil {
		return nil, err
	}
	return &base{root: root, merge: strings.TrimSpace(merge), trees: map[string]string{}}, nil
}

// commitFor is the commit bug was named on, which still holds the bug in
// code the PR adds. It is the merge base when that commit is gone.
func (b *base) commitFor(bug thread) string {
	if bug.Commit != "" {
		if _, err := git.Output(b.root, "cat-file", "-e", bug.Commit+"^{commit}"); err == nil {
			return bug.Commit
		}
	}
	return b.merge
}

// rename is one test file the PR adds, changes or renames from old.
type rename struct{ old, path string }

// testChanges lists the Go test files the PR changes since commit.
func (b *base) testChanges(commit string) ([]rename, error) {
	lines, err := git.Lines(b.root, "diff", "--name-status", "-M", "--diff-filter=AMR", commit, "HEAD", "--", "*_test.go")
	if err != nil {
		return nil, err
	}
	changes := make([]rename, 0, len(lines))
	for _, line := range lines {
		fields := strings.Split(line, "\t")
		changes = append(changes, rename{old: fields[1], path: fields[len(fields)-1]})
	}
	return changes, nil
}

// catches says why the named test does not prove the bug fixed. It says ""
// when the PR adds or changes the test, which passes here and fails on commit.
func (b *base) catches(commit, name string) (string, error) {
	changes, err := b.testChanges(commit)
	if err != nil {
		return "", err
	}
	file, body := declaring(changes, name, b.headSource)
	if file == "" {
		return fmt.Sprintf("names `%s`, which no test file this PR changes declares", name), nil
	}
	if _, was := declaringIn(file, name, b.sourceAt(commit)); was == body {
		return fmt.Sprintf("names `%s`, which this PR does not change", name), nil
	}
	return b.proves(commit, name, file, changes)
}

// proves runs the test on this branch, where it must pass, then on commit,
// where it must fail.
func (b *base) proves(commit, name, file string, changes []rename) (string, error) {
	here, err := runTest(filepath.Join(b.root, filepath.Dir(file)), name)
	if err != nil || here != passed {
		return fmt.Sprintf("names `%s`, which does not pass on this branch", name), err
	}
	there, err := b.atCommit(commit, filepath.Dir(file), name, changes)
	return before(name, commit, there), err
}

// before says why a test that ended so on commit, before the fix, does not
// show the bug, or "" when it failed there.
func before(name, commit, ended string) string {
	switch ended {
	case failed:
		return ""
	case passed:
		return fmt.Sprintf("names `%s`, which passes on commit %.7s, so it does not catch the bug", name, commit)
	}
	return fmt.Sprintf("names `%s`, which does not build or run on commit %.7s, so it cannot show the bug", name, commit)
}

// declaring finds the changed test file that declares the test name, and the
// test's source there.
func declaring(changes []rename, name string, source func(file string) []byte) (string, string) {
	for _, c := range changes {
		if ok, body := declaringIn(c.path, name, source); ok {
			return c.path, body
		}
	}
	return "", ""
}

// declaringIn reports whether file's source declares the function name, and
// its source text.
func declaringIn(file, name string, source func(file string) []byte) (bool, string) {
	src := source(file)
	parsed, err := parser.ParseFile(token.NewFileSet(), file, src, parser.SkipObjectResolution)
	if err != nil {
		return false, ""
	}
	fn := function(parsed, name)
	if fn == nil {
		return false, ""
	}
	return true, string(src[fn.Pos()-parsed.FileStart : fn.End()-parsed.FileStart])
}

// function is the top-level function name in parsed, or nil.
func function(parsed *ast.File, name string) *ast.FuncDecl {
	for _, d := range parsed.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == name {
			return fn
		}
	}
	return nil
}

// headSource is file as the PR leaves it.
func (b *base) headSource(file string) []byte {
	src, _ := os.ReadFile(filepath.Join(b.root, file))
	return src
}

// sourceAt reads a file at commit, nil when it did not exist there.
func (b *base) sourceAt(commit string) func(file string) []byte {
	return func(file string) []byte {
		src, err := git.Output(b.root, "show", commit+":"+file)
		if err != nil {
			return nil
		}
		return []byte(src)
	}
}

// The ends of one test run.
const (
	passed = "passed"
	failed = "failed"
	absent = "did not run"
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

// atCommit runs the test name in dir on commit, beside the PR's test files of
// that folder. It then puts the worktree back.
func (b *base) atCommit(commit, dir, name string, changes []rename) (string, error) {
	tree, err := b.tree(commit)
	if err != nil {
		return "", err
	}
	defer func() {
		_, _ = git.Output(tree, "reset", "--hard", "--quiet")
		_, _ = git.Output(tree, "clean", "-fdq")
	}()
	for _, c := range changes {
		if filepath.Dir(c.path) == dir {
			if err := b.overlay(tree, c); err != nil {
				return "", checkkit.Internal(err)
			}
		}
	}
	return runTest(filepath.Join(tree, dir), name)
}

// overlay puts the PR's copy of a changed test file into tree, dropping the
// copy a rename left behind.
func (b *base) overlay(tree string, c rename) error {
	_ = os.Remove(filepath.Join(tree, c.old))
	at := filepath.Join(tree, c.path)
	return errors.Join(os.MkdirAll(filepath.Dir(at), 0o755), os.WriteFile(at, b.headSource(c.path), 0o644))
}

// tree is the worktree of commit, made once.
func (b *base) tree(commit string) (string, error) {
	if tree, ok := b.trees[commit]; ok {
		return tree, nil
	}
	dir, err := os.MkdirTemp("", "review-bug-base-")
	if err != nil {
		return "", checkkit.Internal(err)
	}
	tree := filepath.Join(dir, "tree")
	b.trees[commit] = tree
	_, err = git.Output(b.root, "worktree", "add", "--detach", "--quiet", tree, commit)
	return tree, err
}

// close removes every worktree it made.
func (b *base) close() {
	for _, tree := range b.trees {
		_, _ = git.Output(b.root, "worktree", "remove", "--force", tree)
		_ = os.RemoveAll(filepath.Dir(tree))
	}
}
