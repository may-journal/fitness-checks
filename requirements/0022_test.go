package requirements

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func Test0022_1(t *testing.T) {
	t.Parallel()
	one, many := changedTestsGitCalls(t, 1), changedTestsGitCalls(t, 40)
	if one == 0 || many != one {
		t.Errorf("a commit of 40 Swift files started git %d times and a commit of one %d times, want the same", many, one)
	}
}

func Test0022_2(t *testing.T) {
	t.Parallel()
	files := map[string]string{"App/Clock.swift": "struct Clock {}\n"}
	without := pickingGitCalls(t, files)
	files["docs/requirements/coverage.json"] = `{"0001.1": ["App/Clock.swift"]}`
	if with := pickingGitCalls(t, files, "Suite/test0001_1()"); without == 0 || with != without {
		t.Errorf("a commit started git %d times with a coverage map and %d times without one, want the same", with, without)
	}
}

// changedTestsGitCalls counts the git calls that requirement-tests makes for a
// commit of n Swift files, each with a test of its own.
func changedTestsGitCalls(t *testing.T, n int) int {
	t.Helper()
	files := map[string]string{}
	var want []string
	for i := range n {
		name := fmt.Sprintf("test0001_%d", 100+i)
		files["Tests/"+name+".swift"] = "extension Suite {\n  @Test func " + name + "() {}\n}\n"
		want = append(want, "Suite/"+name+"()")
	}
	return pickingGitCalls(t, files, want...)
}

// pickingGitCalls counts the git calls that requirement-tests makes for a
// commit of files, which runs the tests in want.
func pickingGitCalls(t *testing.T, files map[string]string, want ...string) int {
	t.Helper()
	config := `{"policy": "external", "checks": ["requirement-tests"], "requirements": {"testFolders": [{"command": "echo $TESTS > ran", "folders": ["Tests"]}]}}`
	repo := example(t, "happyRepo", map[string]string{".fitnessrc.json": config + "\n", "Tests/Suite.swift": "struct Suite {\n  @Test func test0001_1() {}\n}\n"})
	write(t, repo, files)
	git(t, repo, "add", "-A")
	path, calls := loggedGit(t)
	out, code := fitness(t, repo, []string{path, "FITNESS_INTERNAL_HOOK=pre-commit"}, "requirement-tests")
	sees(t, out, code, 0)
	if ran, _ := os.ReadFile(filepath.Join(repo, "ran")); strings.TrimSpace(string(ran)) != strings.Join(want, " ") {
		t.Errorf("the commit ran %q, want %q", ran, want)
	}
	return occurrences(calls, "\n")
}
