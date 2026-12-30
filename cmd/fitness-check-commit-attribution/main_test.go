package main

import (
	"os"
	"slices"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

func TestMain(m *testing.M) {
	acceptance.KeepHostGitOut()
	os.Exit(m.Run())
}

func Test0001_4(t *testing.T) {
	failure := checkkit.Fail(1, missingTrailers(bare)...)
	t.Run("0001.4.1 a branch without commits of its own passes", func(t *testing.T) {
		judges(t, "", checkkit.Pass(0))
	})
	t.Run("0001.4.2 the hook before a commit judges no earlier message", func(t *testing.T) {
		judges(t, "pre-commit", checkkit.Pass(0), bare)
	})
	t.Run("0001.4.3 a branch whose own last commit lacks the trailers fails naming each", func(t *testing.T) {
		judges(t, "", failure, bare)
		judges(t, "pre-push", failure, bare)
	})
	t.Run("0001.4.4 a later commit with both trailers passes counting one file", func(t *testing.T) {
		judges(t, "", checkkit.Pass(1), bare, trailers)
	})
}

const (
	// trailers is a commit message carrying both AI trailers.
	trailers = "feat(api): add endpoint\n\nAI-Tools: Claude Code\nAI-Models: Opus 4.8\n"
	// bare is a commit message without either trailer.
	bare = "feat(api): add paging\n\nJust a body.\n"
)

// judges fails t unless the check in hook gives want on a new branch with
// own commits. The last commit on its main lacks the trailers.
func judges(t *testing.T, hook string, want checkkit.Result, own ...string) {
	t.Helper()
	t.Setenv("FITNESS_INTERNAL_HOOK", hook)
	repo := t.TempDir()
	acceptance.Commit(t, repo, nil, trailers)
	acceptance.Commit(t, repo, nil, bare)
	acceptance.Git(t, repo, "update-ref", "refs/remotes/origin/main", "HEAD")
	for _, message := range own {
		acceptance.Commit(t, repo, nil, message)
	}
	got, err := run(repo, nil)
	acceptance.MustDo(t, err)
	if got.FilesChecked != want.FilesChecked || !slices.Equal(got.Errors, want.Errors) {
		t.Errorf("hook %q after %d commits: got %+v, want %+v", hook, len(own), got, want)
	}
}
