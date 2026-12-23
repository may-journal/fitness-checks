package requirements

import (
	"fmt"
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

func Test0021_1(t *testing.T) {
	t.Parallel()
	one, many := storybookGitCalls(t, 1), storybookGitCalls(t, 40)
	if one == 0 || many != one {
		t.Errorf("the check started git %d times for 40 docs and %d times for one, want the same", many, one)
	}
}

// storybookGitCalls counts the git calls of a run on a Storybook app of n requirement
// docs. The first doc gains a WHEN before its old one.
func storybookGitCalls(t *testing.T, n int) int {
	t.Helper()
	files := map[string]string{}
	for i := 1; i <= n; i++ {
		id := fmt.Sprintf("%04d", i)
		files["docs/requirements/"+id+"-sums.md"] = strings.Replace(acceptance.DocWith(acceptance.Chain("0001.1", 1)), "# 0001", "# "+id, 1)
		files["App/Page"+id+".swift"] = "import Storybook\n\n#Preview(\"" + id + ".1.1 Sum\") { Text(\"sum\") }\n"
	}
	repo := example(t, "happyRepo", files)
	first := "docs/requirements/0001-sums.md"
	write(t, repo, map[string]string{
		first:                strings.Replace(files[first], "      1. WHEN", "      1. WHEN I start\n         1. THEN I see zero\n      2. WHEN", 1),
		"App/Page0001.swift": "import Storybook\n\n#Preview(\"0001.1.1 Zero\") { Text(\"0\") }\n#Preview(\"0001.1.2 Sum\") { Text(\"sum\") }\n",
	})
	path, calls := loggedGit(t)
	out, code := fitness(t, repo, []string{path}, "--policy=external", "--checks=swift-storybook-requirements", "--all")
	sees(t, out, code, 0, "All 1 checks passed")
	return occurrences(calls, "\n")
}
