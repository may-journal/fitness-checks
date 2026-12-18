// Package requirements proves the fix-has-failing-test check's
// docs/requirements as a user meets them. Each test runs the installer at
// FITNESS_INSTALL on a Go repo whose PR fixes a bug. A stand-in gh reads the PR.
package requirements

import (
	"encoding/json"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

// TestMain lets this test binary stand in for gh, which reads the PR, and
// for go, whose calls a test counts.
func TestMain(m *testing.M) {
	acceptance.Main(m, "gh", "go")
}

// The adder before and after the PR's fix: the base subtracts.
const (
	buggy = "package adder\n\n// Add returns the sum of a and b.\nfunc Add(a, b int) int {\n\treturn a - b\n}\n"
	fixed = "package adder\n\n// Add returns the sum of a and b.\nfunc Add(a, b int) int {\n\treturn a + b\n}\n"
)

// testFile is an adder_test.go holding the given test functions.
func testFile(funcs ...string) string {
	src := "package adder\n\nimport \"testing\"\n"
	for _, f := range funcs {
		src += "\n" + f
	}
	return src
}

// The PR's tests: sums catches the bug, runs passes either way, broken fails
// either way, and doubles needs Double, which the base lacks.
const (
	sums    = "func TestAddSums(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"2 + 3 is not 5\")\n\t}\n}\n"
	runs    = "func TestAddRuns(t *testing.T) {\n\t_ = Add(2, 3)\n}\n"
	broken  = "func TestAddBroken(t *testing.T) {\n\tt.Fatal(\"never passes\")\n}\n"
	doubles = "func TestDouble(t *testing.T) {\n\tif Double(2) != 4 {\n\t\tt.Fatal(\"2 doubled is not 4\")\n\t}\n}\n"
	double  = "package adder\n\n// Double returns twice a.\nfunc Double(a int) int {\n\treturn Add(a, a)\n}\n"
)

// pull is a repo whose main holds the buggy adder and whose PR branch commits
// files on top.
func pull(t *testing.T, files map[string]string) string {
	t.Helper()
	repo := acceptance.Example(t, "happyRepo", acceptance.With(acceptance.GoRepo(), map[string]string{"adder.go": buggy}))
	acceptance.Git(t, repo, "update-ref", "refs/remotes/origin/main", "HEAD")
	acceptance.Commit(t, repo, files, "fix(adder): add instead of subtract")
	return repo
}

// fixing is a PR that fixes Add and adds the given tests.
func fixing(t *testing.T, funcs ...string) string {
	t.Helper()
	return pull(t, map[string]string{"adder.go": fixed, "adder_test.go": testFile(funcs...)})
}

// judged runs the check on repo as PR 41 of may-journal/app, whose title and
// description gh prints.
func judged(t *testing.T, repo, title, body string) (string, int, acceptance.Replays) {
	t.Helper()
	pr, _ := json.Marshal(map[string]string{"title": title, "body": body, "base": "main"})
	rp := acceptance.StandIn(t, map[string][]acceptance.Response{"gh": {
		{Match: []string{"repos/may-journal/app/pulls/41"}, Stdout: string(pr) + "\n"},
	}})
	out, code := acceptance.Fitness(t, repo, rp.Env, "fix-has-failing-test", "--pr", "may-journal/app#41")
	return out, code, rp
}

// fixTitle is a fix PR's title.
const fixTitle = "fix(adder): add instead of subtract"

func Test0001_1(t *testing.T) {
	t.Parallel()
	t.Run("0001.1.1 a test that fails on the base and passes on the head passes", func(t *testing.T) {
		t.Parallel()
		out, code, _ := judged(t, fixing(t, sums, runs), fixTitle, "")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("0001.1.2 tests that all pass on the base fail naming each", func(t *testing.T) {
		t.Parallel()
		out, code, _ := judged(t, fixing(t, runs), fixTitle, "")
		acceptance.Sees(t, out, code, 1, "fix PR may-journal/app#41 has no test that fails on base commit", "`TestAddRuns` passed")
	})
	t.Run("0001.1.3 a test that fails on the head fails naming it", func(t *testing.T) {
		t.Parallel()
		out, code, _ := judged(t, fixing(t, sums, broken), fixTitle, "")
		acceptance.Sees(t, out, code, 1, "changes `TestAddBroken` in adder_test.go, which failed on this branch")
	})
	t.Run("0001.1.4 a test that does not build on the base fails", func(t *testing.T) {
		t.Parallel()
		repo := pull(t, map[string]string{"adder.go": fixed, "double.go": double, "adder_test.go": testFile(doubles)})
		out, code, _ := judged(t, repo, fixTitle, "")
		acceptance.Sees(t, out, code, 1, "`TestDouble` did not build or run")
	})
}

func Test0001_2(t *testing.T) {
	t.Parallel()
	t.Run("0001.2 a fix PR with no test fails naming the PR and both fixes", func(t *testing.T) {
		t.Parallel()
		out, code, _ := judged(t, pull(t, map[string]string{"adder.go": fixed}), fixTitle, "")
		acceptance.Sees(t, out, code, 1, "fix PR may-journal/app#41 adds or changes no Go test",
			"add or change a Go test that fails without the fix, or write `No failing test: <reason>` in the PR description")
	})
}

func Test0001_3(t *testing.T) {
	t.Parallel()
	t.Run("0001.3.1 a description saying why no test can show the bug passes", func(t *testing.T) {
		t.Parallel()
		out, code, _ := judged(t, pull(t, map[string]string{"adder.go": fixed}), fixTitle, "Fixes the sum.\n\nNo failing test: the build broke, no test runs.\n")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("0001.3.2 an opt-out with no reason fails", func(t *testing.T) {
		t.Parallel()
		out, code, _ := judged(t, pull(t, map[string]string{"adder.go": fixed}), fixTitle, "No failing test:\nFixes the sum.\n")
		acceptance.Sees(t, out, code, 1, "adds or changes no Go test")
	})
}

func Test0001_4(t *testing.T) {
	t.Parallel()
	t.Run("0001.4 a PR that is no fix passes without running a test", func(t *testing.T) {
		t.Parallel()
		rp := acceptance.StandIn(t, map[string][]acceptance.Response{"gh": {
			{Match: []string{"repos/may-journal/app/pulls/41"}, Stdout: `{"title":"feat(adder): add Sum","body":"","base":"main"}` + "\n"},
		}, "go": nil})
		out, code := acceptance.Fitness(t, pull(t, map[string]string{"adder.go": fixed}), rp.Env, "fix-has-failing-test", "--pr", "may-journal/app#41")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		if calls := rp.Calls("go"); len(calls) > 0 {
			t.Errorf("the check ran go on a PR that is no fix: %q", calls)
		}
	})
}

func Test0001_5(t *testing.T) {
	t.Parallel()
	t.Run("0001.5 a run with no PR passes", func(t *testing.T) {
		t.Parallel()
		repo := acceptance.Example(t, "happyRepo", acceptance.GoRepo())
		out, code := acceptance.Fitness(t, repo, nil, "fix-has-failing-test")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
}
