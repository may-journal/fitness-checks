// cspell:ignore worktree

package main

import (
	"cmp"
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

// base is the commit the pull request branches from, and the Go test files
// the pull request adds or changes since.
type base struct {
	root, commit string
	// tests are the changed `_test.go` files, relative to root.
	tests []string
	// tree is a worktree of commit, made the first time a test runs there.
	tree string
}

// newBase finds the merge base with the branch the PR targets, main unless
// GitHub Actions names another, and the test files changed since.
func newBase(root string) (*base, error) {
	target := "origin/" + cmp.Or(os.Getenv("GITHUB_BASE_REF"), "main")
	commit, err := git.Output(root, "merge-base", "HEAD", target)
	if err != nil {
		return nil, err
	}
	b := &base{root: root, commit: strings.TrimSpace(commit)}
	changed, err := git.Lines(root, "diff", "--name-only", "--diff-filter=AMR", b.commit, "HEAD", "--", "*_test.go")
	b.tests = changed
	return b, err
}

// catches says why the named test does not prove the bug fixed. It says ""
// when the PR adds or changes the test and it fails on the base commit.
func (b *base) catches(name string) (string, error) {
	file, body := b.declaring(name, b.headSource)
	if file == "" {
		return fmt.Sprintf("names `%s`, which no test file this PR changes declares", name), nil
	}
	if _, was := b.declaringIn(file, name, b.baseSource); was == body {
		return fmt.Sprintf("names `%s`, which this PR does not change", name), nil
	}
	passed, err := b.passesAtBase(file, name)
	if err != nil || !passed {
		return "", err
	}
	return fmt.Sprintf("names `%s`, which passes on the base commit %.7s, so it does not catch the bug", name, b.commit), nil
}

// declaring finds the changed test file that declares the test name, and the
// test's source there.
func (b *base) declaring(name string, source func(file string) []byte) (string, string) {
	for _, file := range b.tests {
		if ok, body := b.declaringIn(file, name, source); ok {
			return file, body
		}
	}
	return "", ""
}

// declaringIn reports whether file's source declares the function name, and
// its source text.
func (b *base) declaringIn(file, name string, source func(file string) []byte) (bool, string) {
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

// baseSource is file at the base commit, nil when it did not exist there.
func (b *base) baseSource(file string) []byte {
	src, err := git.Output(b.root, "show", b.commit+":"+file)
	if err != nil {
		return nil
	}
	return []byte(src)
}

// passesAtBase runs the PR's test name on the base commit, whose code lacks
// the fix. A test that does not compile there does not pass.
func (b *base) passesAtBase(file, name string) (bool, error) {
	if err := b.checkout(); err != nil {
		return false, err
	}
	at := filepath.Join(b.tree, file)
	was := b.baseSource(file)
	if err := errors.Join(os.MkdirAll(filepath.Dir(at), 0o755), os.WriteFile(at, b.headSource(file), 0o644)); err != nil {
		return false, checkkit.Internal(err)
	}
	defer restore(at, was)
	cmd := exec.Command("go", "test", "-count=1", "-run", "^"+name+"$", ".")
	cmd.Dir = filepath.Dir(at)
	out := checkkit.ExecCombined(cmd)
	if err := out.EnvErr("go test"); err != nil {
		return false, err
	}
	return out.Code == 0, nil
}

// restore puts the base commit's file back, or removes the PR's file when
// the base had none. The next test then runs on the base alone.
func restore(at string, was []byte) {
	if was == nil {
		_ = os.Remove(at)
		return
	}
	_ = os.WriteFile(at, was, 0o644)
}

// checkout makes the worktree of the base commit once.
func (b *base) checkout() error {
	if b.tree != "" {
		return nil
	}
	dir, err := os.MkdirTemp("", "review-bug-base-")
	if err != nil {
		return checkkit.Internal(err)
	}
	b.tree = filepath.Join(dir, "tree")
	_, err = git.Output(b.root, "worktree", "add", "--detach", "--quiet", b.tree, b.commit)
	return err
}

// close removes the worktree, if one was made.
func (b *base) close() {
	if b.tree == "" {
		return
	}
	_, _ = git.Output(b.root, "worktree", "remove", "--force", b.tree)
	_ = os.RemoveAll(filepath.Dir(b.tree))
}
