// Package requirements proves the review-bug-has-test check's
// docs/requirements as a user meets them. Each test runs the installer at
// FITNESS_INSTALL on a Go repo whose PR fixes a bug. A stand-in gh lists the
// PR's review comments.
package requirements

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

// TestMain lets this test binary stand in for gh, which lists the review
// comments.
func TestMain(m *testing.M) {
	acceptance.Main(m, "gh")
}

// marker is the HTML comment a review step writes into a review bug.
const marker = "<!-- fitness:review-bug -->"

// The adder before and after the PR's fix: the base subtracts.
const (
	buggy = "package adder\n\n// Add returns the sum of a and b.\nfunc Add(a, b int) int {\n\treturn a - b\n}\n"
	fixed = "package adder\n\n// Add returns the sum of a and b.\nfunc Add(a, b int) int {\n\treturn a + b\n}\n"
)

// prTests is the PR's adder_test.go: TestAddSums catches the bug, and
// TestAddRuns passes either way.
const prTests = "package adder\n\nimport \"testing\"\n\nfunc Test0001_1(t *testing.T) {}\n\n" +
	"func TestAddSums(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"2 + 3 is not 5\")\n\t}\n}\n\n" +
	"func TestAddRuns(t *testing.T) {\n\t_ = Add(2, 3)\n}\n"

// bugComment is the review comment that names the bug on adder.go line 5.
const bugComment = `{"id":1,"in_reply_to_id":null,"body":"Important: Add subtracts.\n\n` + marker +
	`","path":"adder.go","line":5,"original_line":5,"html_url":"https://github.com/may-journal/app/pull/41#discussion_r1"}`

// reply is a reply to bugComment, as gh prints it.
func reply(body string) string {
	quoted, _ := json.Marshal(body)
	return `{"id":2,"in_reply_to_id":1,"body":` + string(quoted) + `,"path":"adder.go","line":5,"original_line":5,"html_url":"https://github.com/may-journal/app/pull/41#discussion_r2"}`
}

// judged runs the check on a PR that fixes Add and adds prTests, with gh
// listing comments, one JSON line each.
func judged(t *testing.T, comments ...string) (string, int, acceptance.Replays) {
	t.Helper()
	repo := acceptance.Example(t, "happyRepo", acceptance.With(acceptance.GoRepo(), map[string]string{"adder.go": buggy}))
	acceptance.Git(t, repo, "update-ref", "refs/remotes/origin/main", "HEAD")
	acceptance.Commit(t, repo, map[string]string{"adder.go": fixed, "adder_test.go": prTests}, "fix(adder): add instead of subtract")
	rp := acceptance.StandIn(t, map[string][]acceptance.Response{"gh": {{
		Match:  []string{"api", "--paginate", "repos/may-journal/app/pulls/41/comments"},
		Stdout: strings.Join(comments, "\n") + "\n",
	}}})
	out, code := acceptance.Fitness(t, repo, rp.Env, "review-bug-has-test", "--pr", "may-journal/app#41")
	return out, code, rp
}

func Test0001_1(t *testing.T) {
	t.Parallel()
	t.Run("0001.1.1 a new test that fails on the base passes", func(t *testing.T) {
		t.Parallel()
		out, code, _ := judged(t, bugComment, reply("Fixed: `TestAddSums` covers it."))
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("0001.1.2 a test that passes on the base fails naming it", func(t *testing.T) {
		t.Parallel()
		out, code, _ := judged(t, bugComment, reply("Fixed: TestAddRuns covers it."))
		acceptance.Sees(t, out, code, 1, "review bug at adder.go:5", "names `TestAddRuns`, which passes on the base commit")
	})
	t.Run("0001.1.3 a test the PR leaves unchanged fails", func(t *testing.T) {
		t.Parallel()
		out, code, _ := judged(t, bugComment, reply("Fixed: Test0001_1 covers it."))
		acceptance.Sees(t, out, code, 1, "names `Test0001_1`, which this PR does not change")
	})
}

func Test0001_2(t *testing.T) {
	t.Parallel()
	t.Run("0001.2 a review bug no reply answers fails naming its place and both fixes", func(t *testing.T) {
		t.Parallel()
		out, code, _ := judged(t, bugComment)
		acceptance.Sees(t, out, code, 1, "review bug at adder.go:5 (https://github.com/may-journal/app/pull/41#discussion_r1) has no test",
			"reply naming the new or changed unit test that fails without the fix, or `Not a bug: <reason>`")
	})
}

func Test0001_3(t *testing.T) {
	t.Parallel()
	t.Run("0001.3.1 not a bug with a reason passes", func(t *testing.T) {
		t.Parallel()
		out, code, _ := judged(t, bugComment, reply("Not a bug: callers pass only zero for b."))
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("0001.3.2 not a bug without a reason fails", func(t *testing.T) {
		t.Parallel()
		out, code, _ := judged(t, bugComment, reply("Not a bug:"))
		acceptance.Sees(t, out, code, 1, "review bug at adder.go:5")
	})
}

func Test0001_4(t *testing.T) {
	t.Parallel()
	t.Run("0001.4 comments without the marker pass without running a test", func(t *testing.T) {
		t.Parallel()
		plain := strings.Replace(bugComment, `\n\n`+marker, "", 1)
		out, code, rp := judged(t, plain)
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		if !rp.Called("gh", "repos/may-journal/app/pulls/41/comments") {
			t.Errorf("want the review comments read, got calls %q", rp.Calls("gh"))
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
