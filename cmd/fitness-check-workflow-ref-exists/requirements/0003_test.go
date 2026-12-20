package requirements

import (
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

// manyCalls is a workflow calling three repos at tags, branches and shas.
func manyCalls() (string, *fakeGitHub) {
	workflow := refWorkflow(
		"may-journal/fitness-runner/.github/workflows/ci-reusable.yml@v1",
		"may-journal/fitness-runner/.github/workflows/issue-check-reusable.yml@v1",
		"may-journal/fitness-runner@"+refSha,
		"may-journal/fitness-runner/.github/workflows/auto-merge.yml@main",
		"may-journal/fitness-checks/.github/workflows/release.yml@v2",
		"may-journal/fitness-checks/actions/setup@"+refSha,
		"may-journal/common-swift/.github/workflows/sync.yml@go/v0.3",
	)
	return workflow, &fakeGitHub{world: map[string]repo{
		"may-journal/fitness-runner": {tags: []string{"v1"}, branches: []string{"main"}, commits: []string{refSha}, paths: map[string][]string{
			"v1:.github/workflows/ci-reusable.yml": nil, "v1:.github/workflows/issue-check-reusable.yml": nil, refSha + ":": {"action.yml"},
		}},
		"may-journal/fitness-checks": {tags: []string{"v2"}, commits: []string{refSha}, paths: map[string][]string{
			"v2:.github/workflows/release.yml": nil, refSha + ":actions/setup": {"action.yaml"},
		}},
		"may-journal/common-swift": {tags: []string{"go/v0.3"}, paths: map[string][]string{"go/v0.3:.github/workflows/sync.yml": nil}},
	}}
}

func Test0003_1(t *testing.T) {
	t.Parallel()
	t.Run("0003.1.1 every ref is read in one request and no gh starts", func(t *testing.T) {
		t.Parallel()
		workflow, gh := manyCalls()
		out, code, rp := refRun(t, map[string]string{".github/workflows/ci.yml": workflow, ".github/workflows/release.yml": workflow}, gh)
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		acceptance.PassedWith(t, out, "workflow-ref-exists", "2")
		if got := gh.got(); len(got) != 1 || got[0].auth != "Bearer "+envToken {
			t.Errorf("want one request signed with GH_TOKEN, got %+v", got)
		}
		if calls := rp.Calls("gh"); len(calls) != 0 {
			t.Errorf("want no gh process, got %q", calls)
		}
	})
	t.Run("0003.1.2 with no token variable gh auth token runs once", func(t *testing.T) {
		t.Parallel()
		workflow, gh := manyCalls()
		out, code, rp := refCheck(t, workflow, gh, "GH_TOKEN=", "GITHUB_TOKEN=")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		if calls := rp.Calls("gh"); len(calls) != 1 || calls[0] != "auth token" {
			t.Errorf("want one gh auth token, got %q", calls)
		}
		if got := gh.got(); len(got) != 1 || got[0].auth != "Bearer "+ghToken {
			t.Errorf("want one request signed with the token gh printed, got %+v", got)
		}
	})
	t.Run("0003.1.3 a rate limit notes the calls unverified and passes", func(t *testing.T) {
		t.Parallel()
		workflow, gh := manyCalls()
		gh.answer = `{"data":null,"errors":[{"type":"RATE_LIMITED","message":"API rate limit exceeded for user ID 1."}]}`
		out, code, _ := refCheck(t, workflow, gh)
		acceptance.Sees(t, out, code, 0, "workflow refs were not verified: ", "API rate limit exceeded")
		if row := acceptance.Row(out, "workflow-ref-exists"); strings.Contains(row, "failed") {
			t.Errorf("a rate limit must not fail the check, got row %q", row)
		}
	})
}
