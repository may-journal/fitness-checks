package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

// testFunc is a Go test function's name. TestMain sets a package's tests up
// and is none.
var testFunc = regexp.MustCompile(`^Test[A-Z0-9_]`)

// goTests lists the Go tests the PR adds or changes since the merge base.
// Go runs any test alone, so every test function counts, named for an
// acceptance or not.
func (b *base) goTests() ([]test, error) {
	files, err := b.diff("*_test.go")
	var tests []test
	for _, c := range files {
		tests = append(tests, b.changedIn(c)...)
	}
	return tests, err
}

// changedIn lists the tests in c whose source differs from the merge base's.
func (b *base) changedIn(c rename) []test {
	was, now := functions(c.old, b.sourceAt(c.old)), functions(c.path, b.headSource(c.path))
	var tests []test
	for _, name := range slices.Sorted(maps.Keys(now)) {
		if testFunc.MatchString(name) && name != "TestMain" && was[name] != now[name] {
			tests = append(tests, test{label: name, name: name, file: c})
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

// runGo runs the Go test t alone in its folder under tree and says how it
// ended.
func runGo(tree string, t test) (string, error) {
	cmd := exec.Command("go", "test", "-count=1", "-v", "-run", "^"+t.name+"$", ".")
	cmd.Dir = filepath.Join(tree, filepath.Dir(t.file.path))
	out := checkkit.ExecCombined(cmd)
	if err := out.EnvErr("go test"); err != nil {
		return "", err
	}
	switch {
	case strings.Contains(out.Stdout, "--- PASS: "+t.name+" "):
		return passed, nil
	case strings.Contains(out.Stdout, "--- FAIL: "+t.name+" "):
		return failed, nil
	case strings.Contains(out.Stdout, "--- SKIP: "+t.name+" "):
		return skipped, nil
	}
	return absent, nil
}
