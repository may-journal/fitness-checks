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

// changedTestsGitCalls counts the git calls that requirement-tests makes for a
// commit of n Swift files, each with a test of its own.
func changedTestsGitCalls(t *testing.T, n int) int {
	t.Helper()
	config := `{"policy": "external", "checks": ["requirement-tests"], "requirements": {"testFolders": [{"command": "echo $TESTS > ran", "folders": ["Tests"]}]}}`
	repo := example(t, "happyRepo", map[string]string{".fitnessrc.json": config + "\n", "Tests/Suite.swift": "struct Suite {}\n"})
	var want []string
	for i := range n {
		name := fmt.Sprintf("test0001_%d", 100+i)
		write(t, repo, map[string]string{"Tests/" + name + ".swift": "extension Suite {\n  @Test func " + name + "() {}\n}\n"})
		want = append(want, "Suite/"+name+"()")
	}
	git(t, repo, "add", "-A")
	path, calls := loggedGit(t)
	out, code := fitness(t, repo, []string{path, "FITNESS_INTERNAL_HOOK=pre-commit"}, "requirement-tests")
	sees(t, out, code, 0, "All 1 checks passed")
	if ran, _ := os.ReadFile(filepath.Join(repo, "ran")); strings.TrimSpace(string(ran)) != strings.Join(want, " ") {
		t.Errorf("the commit ran %q, want every changed file's test", ran)
	}
	return occurrences(calls, "\n")
}
