// Package requirements proves the workflow-ref-exists check's docs/requirements as a
// user meets them. Each test runs the installer at FITNESS_INSTALL in a copied
// example repo, with a fake GitHub answering from the repos it holds.
package requirements

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

func TestMain(m *testing.M) {
	acceptance.Main(m, "gh")
}

func Test0001_1(t *testing.T) {
	t.Parallel()
	t.Run("0001.1.1 paths present at their refs pass", func(t *testing.T) {
		t.Parallel()
		out, code, _ := refCheck(t, refWorkflow(
			"may-journal/fitness-runner/.github/workflows/ci-reusable.yml@v1",
			"may-journal/fitness-runner@"+refSha,
		), &fakeGitHub{world: map[string]repo{"may-journal/fitness-runner": {
			tags: []string{"v1"}, commits: []string{refSha},
			paths: map[string][]string{"v1:.github/workflows/ci-reusable.yml": nil, refSha + ":": {"README.md", "action.yml"}},
		}}})
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		acceptance.PassedWith(t, out, "workflow-ref-exists", "1")
	})
	t.Run("0001.1.2 a workflow missing at its tag fails naming file then line then path then ref", func(t *testing.T) {
		t.Parallel()
		out, code, _ := refCheck(t, refWorkflow(
			"may-journal/fitness-runner/.github/workflows/comment-check-reusable.yml@v1",
		), &fakeGitHub{world: map[string]repo{"may-journal/fitness-runner": {tags: []string{"v1"}}}})
		acceptance.Sees(t, out, code, 1, ".github/workflows/ci.yml: line 5: may-journal/fitness-runner/.github/workflows/comment-check-reusable.yml@v1: "+
			".github/workflows/comment-check-reusable.yml does not exist at v1")
	})
	t.Run("0001.1.3 an unknown ref or sha fails naming file then line then ref", func(t *testing.T) {
		t.Parallel()
		badSha := strings.Repeat("0", 40)
		out, code, _ := refCheck(t, refWorkflow("may-journal/fitness-runner@v9", "may-journal/fitness-runner@"+badSha),
			&fakeGitHub{world: map[string]repo{"may-journal/fitness-runner": {tags: []string{"v1"}, branches: []string{"main"}}}})
		acceptance.Sees(t, out, code, 1, ".github/workflows/ci.yml: line 5: may-journal/fitness-runner@v9: v9 is not a tag, a branch, or a full commit sha",
			".github/workflows/ci.yml: line 7: may-journal/fitness-runner@"+badSha+": no commit "+badSha+" exists")
		if n := strings.Count(out, ".github/workflows/ci.yml: line"); n != 2 {
			t.Errorf("want the file and line named for each bad ref, got %d findings:\n%s", n, out)
		}
	})
	t.Run("0001.1.4 local and other owner calls are not read", func(t *testing.T) {
		t.Parallel()
		gh := &fakeGitHub{world: map[string]repo{"may-journal/fitness-runner": {branches: []string{"main"}}}}
		out, code, _ := refCheck(t, refWorkflow(
			"./.github/workflows/local.yml",
			"actions/checkout@v4",
			"may-journal/fitness-runner/.github/workflows/ci-reusable.yml@${{ inputs.ref }}",
			"may-journal/fitness-runner/.github/workflows/ci-reusable.yml@main",
		)+"  script:\n    runs-on: ubuntu-latest\n    steps:\n      - run: |\n          echo 'uses: may-journal/fitness-runner/nope.yml@v1' > caller.yml\n", gh)
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		if asked := strings.Join(gh.asked(), "\n"); regexp.MustCompile(`local\.yml|checkout|inputs\.ref|nope\.yml`).MatchString(asked) {
			t.Errorf("an ignored line read GitHub: %q", asked)
		}
		if strings.Contains(out, ".github/workflows/ci.yml: line") {
			t.Errorf("a call that is not read produced a finding:\n%s", out)
		}
	})
	t.Run("0001.1.5 a repo with no workflows passes with no files", func(t *testing.T) {
		t.Parallel()
		out, code := acceptance.Fitness(t, acceptance.Example(t, "happyRepo", nil), nil, "workflow-ref-exists")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		acceptance.PassedWithNoFiles(t, out, "workflow-ref-exists")
	})
	t.Run("0001.1.6 a call many workflow files hold is read once", func(t *testing.T) {
		t.Parallel()
		workflow := refWorkflow("may-journal/fitness-runner/.github/workflows/ci-reusable.yml@v1", "may-journal/fitness-runner@"+refSha)
		files := map[string]string{".github/workflows/ci.yml": workflow, ".github/workflows/release.yml": workflow, ".github/workflows/nightly.yml": workflow}
		gh := &fakeGitHub{world: map[string]repo{"may-journal/fitness-runner": {
			tags: []string{"v1"}, commits: []string{refSha},
			paths: map[string][]string{"v1:.github/workflows/ci-reusable.yml": nil, refSha + ":": {"README.md", "action.yml"}},
		}}}
		out, code, _ := refRun(t, files, gh)
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		acceptance.PassedWith(t, out, "workflow-ref-exists", "3")
		for _, q := range []string{"may-journal/fitness-runner v1:.github/workflows/ci-reusable.yml", "may-journal/fitness-runner " + refSha + ":"} {
			if n := count(gh.asked(), q); n != 1 {
				t.Errorf("three files holding the same calls asked GitHub %q %d times, want once: %q", q, n, gh.asked())
			}
		}
	})
	t.Run("0001.1.7 a repo of another org reads only its own org's calls, its owner taken from Actions or from its origin", func(t *testing.T) {
		t.Parallel()
		workflow := refWorkflow("acme/tools/.github/workflows/ci.yml@v2", "may-journal/fitness-runner/.github/workflows/ci-reusable.yml@v1")
		world := map[string]repo{"acme/tools": {tags: []string{"v1"}}, "may-journal/fitness-runner": {}}
		inActions := &fakeGitHub{world: world}
		out, code, _ := refCheck(t, workflow, inActions, "GITHUB_REPOSITORY=acme/app")
		acceptance.Sees(t, out, code, 1, ".github/workflows/ci.yml: line 5: acme/tools/.github/workflows/ci.yml@v2: v2 is not a tag, a branch, or a full commit sha")
		fromOrigin := &fakeGitHub{world: world}
		repo := acceptance.Example(t, "happyRepo", map[string]string{".github/workflows/ci.yml": workflow})
		acceptance.Git(t, repo, "remote", "add", "origin", "git@github.com:acme/app.git")
		out, code, _ = refRunIn(t, repo, fromOrigin, "GITHUB_REPOSITORY=")
		acceptance.Sees(t, out, code, 1, "acme/tools/.github/workflows/ci.yml@v2: v2 is not a tag")
		for _, gh := range []*fakeGitHub{inActions, fromOrigin} {
			if asked := strings.Join(gh.asked(), "\n"); !strings.Contains(asked, "acme/tools") || strings.Contains(asked, "may-journal") {
				t.Errorf("want only acme's call read, got %q", asked)
			}
		}
	})
}

// Not parallel: a wall-clock limit beside other tests would time their load.
func Test0001_2(t *testing.T) {
	t.Run("0001.2.1 a repo the token cannot read is skipped with a note", func(t *testing.T) {
		t.Parallel()
		out, code, _ := refCheck(t, refWorkflow("may-journal/hub/.github/workflows/sync.yml@v1"),
			&fakeGitHub{world: map[string]repo{"may-journal/hub": {hidden: true}}})
		acceptance.Sees(t, out, code, 0, ".github/workflows/ci.yml: line 5: may-journal/hub/.github/workflows/sync.yml@v1: skipped, may-journal/hub cannot be read with this token")
	})
	t.Run("0001.2.2 calls GitHub could not answer are noted and the findings kept", func(t *testing.T) {
		t.Parallel()
		out, code, _ := refCheck(t, refWorkflow(
			"may-journal/fitness-runner/.github/workflows/nope.yml@v1",
			"may-journal/hub/.github/workflows/sync.yml@v1",
			"may-journal/journey/.github/workflows/build.yml@v1",
		), &fakeGitHub{world: map[string]repo{
			"may-journal/fitness-runner": {tags: []string{"v1"}},
			"may-journal/hub":            {refused: "Resource not accessible by integration"},
			"may-journal/journey":        {failed: "Something went wrong while executing your query."},
		}})
		acceptance.Sees(t, out, code, 1, ".github/workflows/ci.yml: line 5: may-journal/fitness-runner/.github/workflows/nope.yml@v1: .github/workflows/nope.yml does not exist at v1",
			".github/workflows/ci.yml: line 7: may-journal/hub/.github/workflows/sync.yml@v1: skipped, GitHub answered Resource not accessible by integration",
			"workflow refs from .github/workflows/ci.yml line 9 on were not verified: ", "Something went wrong while executing your query.")
	})
	t.Run("0001.2.3 a service that cannot answer passes with info", func(t *testing.T) {
		t.Parallel()
		out, code, _ := refCheck(t, refWorkflow("may-journal/fitness-runner/.github/workflows/ci-reusable.yml@v1"), &fakeGitHub{hangUp: true})
		acceptance.Sees(t, out, code, 0, "workflow refs were not verified: ")
		if strings.Contains(acceptance.Row(out, "workflow-ref-exists"), "failed") {
			t.Errorf("a check whose service cannot answer must not fail, got row %q", acceptance.Row(out, "workflow-ref-exists"))
		}
	})
	t.Run("0001.2.4 pinned calls are read together", func(t *testing.T) {
		// Not parallel: a wall-clock limit beside other tests would time their load.
		var uses []string
		paths := map[string][]string{}
		for i := range slowRefs {
			uses = append(uses, fmt.Sprintf("may-journal/fitness-runner/.github/workflows/w%d.yml@%s", i, refSha))
			paths[fmt.Sprintf("%s:.github/workflows/w%d.yml", refSha, i)] = nil
		}
		gh := &fakeGitHub{wait: slowRead, world: map[string]repo{"may-journal/fitness-runner": {commits: []string{refSha}, paths: paths}}}
		out, code, _ := refCheck(t, refWorkflow(uses...), gh)
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		if n := len(gh.got()); n != 1 {
			t.Errorf("%d slow calls asked GitHub %d times, want once", slowRefs, n)
		}
		took := rowDuration.FindStringSubmatch(acceptance.Row(out, "workflow-ref-exists"))
		if took == nil {
			t.Fatalf("workflow-ref-exists shows no time in %q", acceptance.Row(out, "workflow-ref-exists"))
		}
		if d, _ := time.ParseDuration(took[1] + took[2]); d >= slowRefs*slowRead/2 {
			t.Errorf("workflow-ref-exists took %v on %d reads of %v each, want under %v", d, slowRefs, slowRead, slowRefs*slowRead/2)
		}
	})
}

// refSha is a full commit sha a workflow pins an action to.
const refSha = "6b02ebef8736d2508d47e085806b5b3cd19efa6c"

// refWorkflow is a workflow file whose jobs call each `uses:` value, one
// job per value, so value i sits on line 4+2i.
func refWorkflow(uses ...string) string {
	var b strings.Builder
	b.WriteString("name: CI\non: push\njobs:\n")
	for i, u := range uses {
		b.WriteString("  job" + string(rune('a'+i)) + ":\n    uses: " + u + "\n")
	}
	return b.String()
}

// refCheck runs workflow-ref-exists on happyRepo with .github/workflows/ci.yml
// set to workflow, gh answering GitHub.
func refCheck(t *testing.T, workflow string, gh *fakeGitHub, env ...string) (string, int, acceptance.Replays) {
	t.Helper()
	return refRun(t, map[string]string{".github/workflows/ci.yml": workflow}, gh, env...)
}

// refRun runs workflow-ref-exists on happyRepo with files over it, gh
// answering GitHub. It runs as may-journal/example in Actions with GH_TOKEN
// set unless env says otherwise, and a gh stand-in answers only `gh auth token`.
func refRun(t *testing.T, files map[string]string, gh *fakeGitHub, env ...string) (string, int, acceptance.Replays) {
	t.Helper()
	return refRunIn(t, acceptance.Example(t, "happyRepo", files), gh, env...)
}

// refRunIn runs workflow-ref-exists on repo like refRun.
func refRunIn(t *testing.T, repo string, gh *fakeGitHub, env ...string) (string, int, acceptance.Replays) {
	t.Helper()
	rp := acceptance.StandIn(t, map[string][]acceptance.Response{"gh": {{Match: []string{"auth token"}, Stdout: ghToken + "\n"}}})
	all := append(append(append(rp.Env, "GH_TOKEN="+envToken, "GITHUB_TOKEN=", "GITHUB_REPOSITORY=may-journal/example"), gh.serve(t)...), env...)
	out, code := acceptance.Fitness(t, repo, all, "workflow-ref-exists")
	return out, code, rp
}

const (
	// envToken is the token GH_TOKEN holds unless a test clears it.
	envToken = "token-from-env"
	// ghToken is the token `gh auth token` prints.
	ghToken = "token-from-gh"
)

// count is how many of list equal want.
func count(list []string, want string) int {
	n := 0
	for _, s := range list {
		if s == want {
			n++
		}
	}
	return n
}

// rowDuration matches a results-table row's time, in milliseconds or seconds.
var rowDuration = regexp.MustCompile(`│ (\d+(?:\.\d+)?)(ms|s)\s+│\s*$`)

// slowRefs is how many pinned workflow calls the slow case makes, each
// answered after slowRead. Read one at a time, they take slowRefs*slowRead.
const slowRefs = 8

// slowRead is how long GitHub takes to answer in the slow case. One
// such read keeps the run inside its one-second budget.
const slowRead = 300 * time.Millisecond
