package requirements

import (
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

func Test0004_1(t *testing.T) {
	t.Run("0004.1.1 a repo of another org reads its own org's calls with the engine and checks repos' calls, its owner taken from Actions or from its origin", func(t *testing.T) {
		t.Parallel()
		workflow := refWorkflow("acme/tools/.github/workflows/ci.yml@v2", "engine-org/fitness-runner/.github/workflows/ci-reusable.yml@v1", "other/lib/.github/workflows/ci.yml@v1")
		world := map[string]repo{"acme/tools": {tags: []string{"v1"}}, "engine-org/fitness-runner": {}, "other/lib": {}}
		settings := []string{"FITNESS_RELEASE_REPO=engine-org/fitness-runner", "FITNESS_CHECKS_REPO=checks-org/fitness-checks"}
		inActions := &fakeGitHub{world: world}
		out, code, _ := refCheck(t, workflow, inActions, append(settings, "GITHUB_REPOSITORY=acme/app")...)
		acceptance.Sees(t, out, code, 1, ".github/workflows/ci.yml: line 5: acme/tools/.github/workflows/ci.yml@v2: v2 is not a tag, a branch, or a full commit sha", "engine-org/fitness-runner/.github/workflows/ci-reusable.yml@v1: v1 is not a tag")
		fromOrigin := &fakeGitHub{world: world}
		repo := acceptance.Example(t, "happyRepo", map[string]string{".github/workflows/ci.yml": workflow})
		acceptance.Git(t, repo, "remote", "add", "origin", "git@github.com:acme/app.git")
		out, code, _ = refRunIn(t, repo, fromOrigin, append(settings, "GITHUB_REPOSITORY=")...)
		acceptance.Sees(t, out, code, 1, "acme/tools/.github/workflows/ci.yml@v2: v2 is not a tag", "engine-org/fitness-runner/.github/workflows/ci-reusable.yml@v1: v1 is not a tag")
		for _, gh := range []*fakeGitHub{inActions, fromOrigin} {
			if asked := strings.Join(gh.asked(), "\n"); !strings.Contains(asked, "acme/tools") || strings.Contains(asked, "other/lib") {
				t.Errorf("want acme's and the engine's calls read but no other org's, got %q", asked)
			}
		}
	})
	t.Run("0004.1.2 a repo with no known owner notes that its own org's calls were not read", func(t *testing.T) {
		t.Parallel()
		gh := &fakeGitHub{world: map[string]repo{"acme/tools": {}}}
		out, code, _ := refCheck(t, refWorkflow("acme/tools/.github/workflows/ci.yml@v2"), gh, "GITHUB_REPOSITORY=")
		acceptance.Sees(t, out, code, 0, "this repo's owner is unknown, so calls into its own org were not read")
		if asked := gh.asked(); len(asked) != 0 {
			t.Errorf("want nothing read with no owner known, got %q", asked)
		}
	})
}
