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
type test struct {
	name string
	file rename
}

// testFunc is a Go test function's name. TestMain sets a package's tests up
// and is none.
var testFunc = regexp.MustCompile(`^Test[A-Z0-9_]`)

// changedTests lists the Go tests the PR adds or changes since the merge base.
func (b *base) changedTests() ([]test, error) {
	files, err := b.diff("*_test.go")
	var tests []test
	for _, c := range files {
		tests = append(tests, b.changedIn(c)...)
	}
	return tests, err
}

// diff lists the files under paths the PR adds, changes or renames since the
// merge base, read NUL-separated so git quotes no path.
func (b *base) diff(paths ...string) ([]rename, error) {
	out, err := git.Output(b.root, append([]string{"diff", "-z", "--name-status", "-M", "--diff-filter=AMR", b.merge, "HEAD", "--"}, paths...)...)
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

// changedIn lists the tests in c whose source differs from the merge base's.
func (b *base) changedIn(c rename) []test {
	was, now := functions(c.old, b.sourceAt(c.old)), functions(c.path, b.headSource(c.path))
	var tests []test
	for _, name := range slices.Sorted(maps.Keys(now)) {
		if testFunc.MatchString(name) && name != "TestMain" && was[name] != now[name] {
			tests = append(tests, test{name: name, file: c})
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
		ended, err := runTest(filepath.Join(b.root, filepath.Dir(t.file.path)), t.name)
		if err != nil || ended != passed {
			return fmt.Sprintf("changes `%s` in %s, which %s on this branch", t.name, t.file.path, ended), err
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
	passed  = "passed"
	failed  = "failed"
	skipped = "was skipped"
	absent  = "did not build or run"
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
	case strings.Contains(out.Stdout, "--- SKIP: "+name+" "):
		return skipped, nil
	}
	return absent, nil
}

// atBase runs t on the merge base with the PR's copy of its file and its
// folder's testdata. It then puts the worktree back.
func (b *base) atBase(t test) (string, error) {
	tree, err := b.worktree()
	if err != nil {
		return "", err
	}
	defer func() {
		_, _ = git.Output(tree, "reset", "--hard", "--quiet")
		_, _ = git.Output(tree, "clean", "-fdq")
	}()
	if err := b.layOver(tree, t.file); err != nil {
		return "", err
	}
	return runTest(filepath.Join(tree, filepath.Dir(t.file.path)), t.name)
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
