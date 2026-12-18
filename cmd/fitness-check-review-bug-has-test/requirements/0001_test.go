// Package requirements proves the review-bug-has-test check's
// docs/requirements as a user meets them. Each test runs the installer at
// FITNESS_INSTALL on a Go repo whose PR fixes a bug. A stand-in gh lists the
// PR's review comments.
package requirements

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

// TestMain lets this test binary stand in for gh, which lists the review
// comments, and for go, whose calls a test counts.
func TestMain(m *testing.M) {
	acceptance.Main(m, "gh", "go")
}

// marker is the HTML comment a review step writes into a review bug.
const marker = "<!-- fitness:review-bug -->"

// The adder before and after the PR's fix: the base subtracts.
const (
	buggy = "package adder\n\n// Add returns the sum of a and b.\nfunc Add(a, b int) int {\n\treturn a - b\n}\n"
	fixed = "package adder\n\n// Add returns the sum of a and b.\nfunc Add(a, b int) int {\n\treturn a + b\n}\n"
)

// prTests is the PR's adder_test.go. TestAddSums catches the bug,
// TestAddRuns passes either way, and TestAddBroken fails either way.
const prTests = "package adder\n\nimport \"testing\"\n\nfunc Test0001_1(t *testing.T) {}\n\n" +
	"func TestAddSums(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"2 + 3 is not 5\")\n\t}\n}\n\n" +
	"func TestAddRuns(t *testing.T) {\n\t_ = Add(2, 3)\n}\n\n" +
	"func TestAddBroken(t *testing.T) {\n\tt.Fatal(\"never passes\")\n}\n"

// review is one review comment as gh prints it. It takes the id, the comment
// it replies to or 0, its author, the commit it was written on and its body.
func review(id, replyTo int, user, commit, body string) string {
	c := map[string]any{"id": id, "body": body, "path": "adder.go", "line": 5, "original_line": 5, "user": user,
		"original_commit_id": commit, "html_url": "https://github.com/may-journal/app/pull/41#discussion_r1"}
	if replyTo != 0 {
		c["in_reply_to_id"] = replyTo
	}
	line, _ := json.Marshal(c)
	return string(line)
}

// bug is the review comment that names the bug on adder.go line 5, on commit.
func bug(commit string) string {
	return review(1, 0, "reviewer", commit, "Important: Add subtracts.\n\n"+marker)
}

// reply is a reviewer's reply to bug.
func reply(body string) string {
	return review(2, 1, "reviewer", "", body)
}

// pull is a repo whose main holds given and whose PR branch commits each of
// steps in turn. It returns the repo and each step's commit.
func pull(t *testing.T, given map[string]string, steps ...map[string]string) (string, []string) {
	t.Helper()
	repo := acceptance.Example(t, "happyRepo", acceptance.With(acceptance.GoRepo(), given))
	acceptance.Git(t, repo, "update-ref", "refs/remotes/origin/main", "HEAD")
	commits := make([]string, len(steps))
	for i, files := range steps {
		acceptance.Commit(t, repo, files, "fix(adder): add instead of subtract")
		out, err := exec.Command("git", "-C", repo, "rev-parse", "HEAD").Output()
		acceptance.MustDo(t, err)
		commits[i] = strings.TrimSpace(string(out))
	}
	return repo, commits
}

// judged runs the check on repo as PR 41 of may-journal/app, which author
// opened, with gh listing comments, one JSON line each.
func judged(t *testing.T, repo string, comments ...string) (string, int, acceptance.Replays) {
	t.Helper()
	rp := acceptance.StandIn(t, map[string][]acceptance.Response{"gh": {
		{Match: []string{"repos/may-journal/app/pulls/41/comments"}, Stdout: strings.Join(comments, "\n") + "\n"},
		{Match: []string{"repos/may-journal/app/pulls/41", ".base.ref"}, Stdout: `{"author":"author","base":"main"}` + "\n"},
	}})
	out, code := acceptance.Fitness(t, repo, rp.Env, "review-bug-has-test", "--pr", "may-journal/app#41")
	return out, code, rp
}

// fixedAdd is a PR that fixes Add on top of the buggy base and adds prTests.
func fixedAdd(t *testing.T) string {
	t.Helper()
	repo, _ := pull(t, map[string]string{"adder.go": buggy}, map[string]string{"adder.go": fixed, "adder_test.go": prTests})
	return repo
}

func Test0001_1(t *testing.T) {
	t.Parallel()
	t.Run("0001.1.1 a new test that fails before the fix passes", func(t *testing.T) {
		t.Parallel()
		out, code, _ := judged(t, fixedAdd(t), bug(""), reply("Fixed: `TestAddSums` covers it."))
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("0001.1.2 a test that passes before the fix fails naming it", func(t *testing.T) {
		t.Parallel()
		out, code, _ := judged(t, fixedAdd(t), bug(""), reply("Fixed: TestAddRuns covers it."))
		acceptance.Sees(t, out, code, 1, "review bug at adder.go:5", "names `TestAddRuns`, which passes on commit")
	})
	t.Run("0001.1.3 a test the PR leaves unchanged fails", func(t *testing.T) {
		t.Parallel()
		out, code, _ := judged(t, fixedAdd(t), bug(""), reply("Fixed: Test0001_1 covers it."))
		acceptance.Sees(t, out, code, 1, "names `Test0001_1`, which this PR does not change")
	})
	t.Run("0001.1.4 a test that fails after the fix too fails", func(t *testing.T) {
		t.Parallel()
		out, code, _ := judged(t, fixedAdd(t), bug(""), reply("Fixed: TestAddBroken covers it."))
		acceptance.Sees(t, out, code, 1, "names `TestAddBroken`, which does not pass on this branch")
	})
}

// Double, as the PR first adds it with a bug, then fixes it with its test.
const (
	doubleBuggy = "package adder\n\n// Double returns twice a.\nfunc Double(a int) int {\n\treturn a + a + 1\n}\n"
	doubleFixed = "package adder\n\n// Double returns twice a.\nfunc Double(a int) int {\n\treturn a + a\n}\n"
	doubleTest  = "package adder\n\nimport \"testing\"\n\nfunc TestDouble(t *testing.T) {\n\tif Double(2) != 4 {\n\t\tt.Fatal(\"2 doubled is not 4\")\n\t}\n}\n"
)

func Test0001_6(t *testing.T) {
	t.Parallel()
	newCode := func(t *testing.T) (string, string) {
		repo, commits := pull(t, nil, map[string]string{"double.go": doubleBuggy}, map[string]string{"double.go": doubleFixed, "double_test.go": doubleTest})
		return repo, commits[0]
	}
	t.Run("0001.6.1 a test that fails on the commit the bug was named on passes", func(t *testing.T) {
		t.Parallel()
		repo, named := newCode(t)
		out, code, _ := judged(t, repo, bug(named), reply("Fixed: TestDouble covers it."))
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("0001.6.2 with no such commit the test runs on the merge base", func(t *testing.T) {
		t.Parallel()
		repo, _ := newCode(t)
		out, code, _ := judged(t, repo, bug(""), reply("Fixed: TestDouble covers it."))
		acceptance.Sees(t, out, code, 1, "names `TestDouble`, which does not build or run on commit")
	})
}

func Test0001_2(t *testing.T) {
	t.Parallel()
	t.Run("0001.2 a review bug no reply answers fails naming its place and both fixes", func(t *testing.T) {
		t.Parallel()
		out, code, _ := judged(t, fixedAdd(t), bug(""))
		acceptance.Sees(t, out, code, 1, "review bug at adder.go:5 (https://github.com/may-journal/app/pull/41#discussion_r1) has no test",
			"reply naming the new or changed unit test that fails without the fix, or `Not a bug: <reason>`")
	})
}

func Test0001_3(t *testing.T) {
	t.Parallel()
	t.Run("0001.3.1 a reviewer's not a bug with a reason passes", func(t *testing.T) {
		t.Parallel()
		out, code, _ := judged(t, fixedAdd(t), bug(""), reply("Not a bug: callers pass only zero for b."))
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("0001.3.2 not a bug without a reason or from the author fails", func(t *testing.T) {
		t.Parallel()
		out, code, _ := judged(t, fixedAdd(t), bug(""), reply("Not a bug:"))
		acceptance.Sees(t, out, code, 1, "review bug at adder.go:5")
		out, code, _ = judged(t, fixedAdd(t), bug(""), review(2, 1, "author", "", "Not a bug: callers pass only zero for b."))
		acceptance.Sees(t, out, code, 1, "review bug at adder.go:5")
	})
}

func Test0001_4(t *testing.T) {
	t.Parallel()
	t.Run("0001.4 comments without the marker pass without running a test", func(t *testing.T) {
		t.Parallel()
		plain := review(1, 0, "reviewer", "", "Important: Add subtracts.")
		rp := acceptance.StandIn(t, map[string][]acceptance.Response{"gh": {
			{Match: []string{"repos/may-journal/app/pulls/41/comments"}, Stdout: plain + "\n"},
		}, "go": nil})
		out, code := acceptance.Fitness(t, fixedAdd(t), rp.Env, "review-bug-has-test", "--pr", "may-journal/app#41")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		if calls := rp.Calls("go"); len(calls) > 0 {
			t.Errorf("the check ran go with no review bug: %q", calls)
		}
	})
}

func Test0001_5(t *testing.T) {
	t.Parallel()
	t.Run("0001.5 a run with no PR passes", func(t *testing.T) {
		t.Parallel()
		repo := acceptance.Example(t, "happyRepo", acceptance.GoRepo())
		out, code := acceptance.Fitness(t, repo, nil, "review-bug-has-test")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
}
