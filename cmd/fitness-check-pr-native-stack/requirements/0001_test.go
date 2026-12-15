// Package requirements proves the pr-native-stack check's docs/requirements
// as a user meets them. Each test runs the installer at FITNESS_INSTALL in a
// copied example repo, with gh replayed from GitHub's saved stacks list.
package requirements

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

// TestMain lets this test binary stand in for gh, which answers the stacks
// list.
func TestMain(m *testing.M) {
	acceptance.Main(m, "gh")
}

func Test0001_1(t *testing.T) {
	t.Parallel()
	t.Run("the PR named by --pr", func(t *testing.T) {
		t.Parallel()
		out, code, rp := stacked(t, stackedBody, "--title", "feat: stacked export", "--pr", "may-journal/app#300")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		if !rp.Called("gh", "api", "repos/may-journal/app/stacks") {
			t.Errorf("want the stacks list read, got calls %q", rp.Calls("gh"))
		}
	})
	t.Run("the PR of the Actions event", func(t *testing.T) {
		t.Parallel()
		out, code := fromEvent(t, stackedBody, `{"number":300,"pull_request":{"number":300},"repository":{"full_name":"may-journal/app"}}`)
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("the lower PR naming the PR above it", func(t *testing.T) {
		t.Parallel()
		out, code, _ := stacked(t, "> Adds the export.\n\nNext, #300 stacks on this one.\n", "--pr", "may-journal/app#299")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
}

// stackedBody says the PR stacks on 299, the PR below 300 in stack 328.
const stackedBody = "> Adds the export.\n\nStacks on #299 and https://github.com/may-journal/app/pull/299.\n"

func Test0001_2(t *testing.T) {
	t.Parallel()
	t.Run("0001.2.1 a plain PR whose body stacks on another fails naming the words, their line and the fix", func(t *testing.T) {
		t.Parallel()
		out, code, _ := stacked(t, "> Adds the export.\n\nThis stacks on #299.\n", "--pr", "may-journal/app#41")
		acceptance.Sees(t, out, code, 1, `"stacks on" in line 3 says this PR is stacked, but GitHub holds it in no native stack`,
			"join a native stack with `gh stack link`, or remove the words")
	})
	t.Run("0001.2.2 a plain PR whose title alone says stacked fails naming the title", func(t *testing.T) {
		t.Parallel()
		out, code, _ := stacked(t, "> Adds the export.\n", "--title", "feat: export (stacked)", "--pr", "may-journal/app#41")
		acceptance.Sees(t, out, code, 1, `"stacked" in the title says this PR is stacked`)
		out, code = fromEvent(t, "> Adds the export.\n", `{"pull_request":{"number":41,"title":"feat: export (stacked)"},"repository":{"full_name":"may-journal/app"}}`)
		acceptance.Sees(t, out, code, 1, `"stacked" in the title says this PR is stacked`)
	})
}

func Test0001_3(t *testing.T) {
	t.Parallel()
	t.Run("0001.3.1 a sentence that links a PR above this one fails naming it", func(t *testing.T) {
		t.Parallel()
		out, code, _ := stacked(t, "> Adds the export.\n\nStacked on #300.\n", "--pr", "may-journal/app#299")
		acceptance.Sees(t, out, code, 1, "line 3 links #300, which sits above this PR in native stack 328")
	})
	t.Run("0001.3.2 a sentence that links a PR in another stack fails naming that stack", func(t *testing.T) {
		t.Parallel()
		out, code, _ := stacked(t, "> Adds the export.\n\nStacks onto may-journal/app#51.\n", "--pr", "may-journal/app#300")
		acceptance.Sees(t, out, code, 1, "line 3 links #51, which is in native stack 52, not this PR's stack 328")
		out, code, _ = stacked(t, "> Adds the export.\n\nThis PR stacks on\n#51 for its store.\n", "--pr", "may-journal/app#300")
		acceptance.Sees(t, out, code, 1, "line 3 links #51, which is in native stack 52")
	})
}

func Test0001_4(t *testing.T) {
	t.Parallel()
	repo := acceptance.Example(t, "happyRepo", map[string]string{"body.md": "> Adds the export.\n\nPart of a stack.\n"})
	rp := acceptance.StandIn(t, map[string][]acceptance.Response{"gh": {
		{Match: []string{"repos/may-journal/app/stacks"}, Stderr: "HTTP 502: Bad Gateway\n", Exit: 1},
	}})
	out, code := acceptance.Fitness(t, repo, rp.Env, "pr-native-stack", "--body-file", "body.md", "--pr", "may-journal/app#300")
	acceptance.Sees(t, out, code, 1, "could not read the native stacks of may-journal/app from GitHub", "HTTP 502")
}

func Test0001_5(t *testing.T) {
	t.Parallel()
	body := "> Adds the export.\n\nRun `gh stack submit` here.\n\n```\ngh stack link 41 stacked\n```\n\n" +
		"See [stacked PRs](https://docs.github.com/stacked) and https://example.com/stacks-on.\n\n" +
		"<!-- stacked -->\nOur tech stack logs a stack trace.\n\nCrash seen in a stack trace. Fix the z-index stacking context.\n\n" +
		"This PR is not stacked, and the fix isn't stacked on others.\n\nThe `a\nb` span leaves line numbers whole.\n"
	out, code, rp := stacked(t, body, "--title", "fix: tech stack trace", "--pr", "may-journal/app#41")
	acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	if calls := rp.Calls("gh"); len(calls) != 0 {
		t.Errorf("want no GitHub call for a body that says no stacking words, got %q", calls)
	}
}

func Test0001_6(t *testing.T) {
	t.Parallel()
	repo := acceptance.Example(t, "happyRepo", map[string]string{"body.md": "> Adds the export.\n\nStacks on #299.\n"})
	out, code := acceptance.Fitness(t, repo, nil, "pr-native-stack", "--body-file", "body.md")
	acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	acceptance.PassedWithNoFiles(t, out, "pr-native-stack")
}

func Test0001_7(t *testing.T) {
	t.Parallel()
	for _, pr := range []string{"12", "https://github.com/may-journal/app/pull/12", "may-journal/app/12"} {
		out, code, _ := stacked(t, "> Adds the export.\n\nStacks on #11.\n", "--pr", pr)
		acceptance.Sees(t, out, code, 1, "names no pull request; write it as owner/repo#N")
	}
}

// fromEvent runs the check on body for the PR that the Actions event
// event names, with gh answering stacksAnswer.
func fromEvent(t *testing.T, body, event string) (string, int) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "event.json")
	acceptance.MustDo(t, os.WriteFile(path, []byte(event), 0o644))
	repo := acceptance.Example(t, "happyRepo", map[string]string{"body.md": body})
	rp := acceptance.StandIn(t, map[string][]acceptance.Response{"gh": {stacksAnswer}})
	return acceptance.Fitness(t, repo, append(rp.Env, "GITHUB_EVENT_PATH="+path), "pr-native-stack", "--body-file", "body.md")
}

// stacksAnswer is GitHub's stacks list for may-journal/app as `gh api
// --paginate --jq` prints it: open stacks 328 and 52, and closed stack 315.
var stacksAnswer = acceptance.Response{
	Match: []string{"api", "--paginate", "repos/may-journal/app/stacks"},
	Stdout: `{"number":328,"open":true,"prs":[299,300]}` + "\n" +
		`{"number":52,"open":true,"prs":[50,51]}` + "\n" +
		`{"number":315,"open":false,"prs":[41,42]}` + "\n",
}

// stacked runs `fitness-install -- pr-native-stack --body-file body.md
// <args>` on happyRepo, with gh answering stacksAnswer.
func stacked(t *testing.T, body string, args ...string) (string, int, acceptance.Replays) {
	t.Helper()
	repo := acceptance.Example(t, "happyRepo", map[string]string{"body.md": body})
	rp := acceptance.StandIn(t, map[string][]acceptance.Response{"gh": {stacksAnswer}})
	out, code := acceptance.Fitness(t, repo, rp.Env, append([]string{"pr-native-stack", "--body-file", "body.md"}, args...)...)
	return out, code, rp
}
