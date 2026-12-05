package requirements

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

func Test0002_1(t *testing.T) {
	t.Parallel()
	t.Run("0002.1.1 calls verified within a day pass with no read", func(t *testing.T) {
		t.Parallel()
		out, code, rp := refAgain(t, verifiedCache(t), "CI=")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		if calls := rp.Calls("gh"); len(calls) != 0 {
			t.Errorf("calls verified a moment ago read GitHub again: %q", calls)
		}
	})
	t.Run("0002.1.2 a tag call verified over a day ago is read again", func(t *testing.T) {
		t.Parallel()
		cache := verifiedCache(t)
		verifiedAgo(t, cache, 25*time.Hour)
		out, code, rp := refAgain(t, cache, "CI=")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		if !rp.Called("gh", "git/ref/tags/v1") || !rp.Called("gh", "ci-reusable.yml?ref=v1") {
			t.Errorf("a tag call verified 25 hours ago was not read again: %q", rp.Calls("gh"))
		}
	})
	t.Run("0002.1.3 a sha call verified long ago is not read", func(t *testing.T) {
		t.Parallel()
		cache := verifiedCache(t)
		verifiedAgo(t, cache, 10*365*24*time.Hour)
		out, code, rp := refAgain(t, cache, "CI=")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		if rp.Called("gh", refSha) {
			t.Errorf("a call pinned to a full sha was read again: %q", rp.Calls("gh"))
		}
	})
	t.Run("0002.1.4 CI reads each tag call again and no sha call", func(t *testing.T) {
		t.Parallel()
		out, code, rp := refAgain(t, verifiedCache(t), "CI=true")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		if !rp.Called("gh", "git/ref/tags/v1") || !rp.Called("gh", "ci-reusable.yml?ref=v1") {
			t.Errorf("CI did not read the tag call again: %q", rp.Calls("gh"))
		}
		if rp.Called("gh", refSha) {
			t.Errorf("CI read a call pinned to a full sha again: %q", rp.Calls("gh"))
		}
	})
	t.Run("0002.1.5 a failed call is read and failed again", func(t *testing.T) {
		t.Parallel()
		cache := ownCache(t)
		files := map[string]string{".github/workflows/ci.yml": refWorkflow("may-journal/fitness-runner/.github/workflows/nope.yml@v1")}
		saved := []acceptance.Response{
			found("repos/may-journal/fitness-runner/git/ref/tags/v1", `{"ref":"refs/tags/v1"}`),
			notFound("repos/may-journal/fitness-runner/contents/.github/workflows/nope.yml?ref=v1"),
			found("repos/may-journal/fitness-runner", `{"full_name":"may-journal/fitness-runner"}`),
		}
		refRun(t, cache, files, saved, "CI=")
		out, code, rp := refRun(t, cache, files, saved, "CI=")
		acceptance.Sees(t, out, code, 1, ".github/workflows/nope.yml does not exist at v1")
		if !rp.Called("gh", "nope.yml?ref=v1") {
			t.Errorf("a call that failed was not read again: %q", rp.Calls("gh"))
		}
	})
	t.Run("0002.1.6 a call many workflow files hold is read once", func(t *testing.T) {
		t.Parallel()
		workflow := refWorkflow(verifiedCalls...)
		files := map[string]string{".github/workflows/ci.yml": workflow, ".github/workflows/release.yml": workflow, ".github/workflows/nightly.yml": workflow}
		out, code, rp := refRun(t, ownCache(t), files, verifiedAnswers, "CI=")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		acceptance.PassedWith(t, out, "workflow-ref-exists", "3")
		if reads := len(rp.Calls("gh")); reads != len(verifiedAnswers) {
			t.Errorf("three files holding the same calls read GitHub %d times, want %d: %q", reads, len(verifiedAnswers), rp.Calls("gh"))
		}
	})
}

// verifiedCalls are a tag call and a full sha call, and verifiedAnswers GitHub's answers that verify both.
var (
	verifiedCalls   = []string{"may-journal/fitness-runner/.github/workflows/ci-reusable.yml@v1", "may-journal/fitness-runner@" + refSha}
	verifiedAnswers = []acceptance.Response{
		found("repos/may-journal/fitness-runner/git/ref/tags/v1", `{"ref":"refs/tags/v1"}`),
		found("repos/may-journal/fitness-runner/contents/.github/workflows/ci-reusable.yml?ref=v1", `{"name":"ci-reusable.yml"}`),
		found("repos/may-journal/fitness-runner/contents?ref="+refSha, `[{"name":"README.md"},{"name":"action.yml"}]`),
	}
)

// verifiedCache is a cache folder in which a run just verified verifiedCalls.
func verifiedCache(t *testing.T) string {
	t.Helper()
	cache := ownCache(t)
	out, code, rp := refAgain(t, cache, "CI=")
	acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	if reads := len(rp.Calls("gh")); reads != len(verifiedAnswers) {
		t.Fatalf("the first run read GitHub %d times, want %d: %q", reads, len(verifiedAnswers), rp.Calls("gh"))
	}
	return cache
}

// refAgain runs the check on verifiedCalls with cache, GitHub ready to verify them.
func refAgain(t *testing.T, cache string, env ...string) (string, int, acceptance.Replays) {
	t.Helper()
	return refRun(t, cache, map[string]string{".github/workflows/ci.yml": refWorkflow(verifiedCalls...)}, verifiedAnswers, env...)
}

// verifiedAgo restamps every call remembered in cache as verified ago before now.
func verifiedAgo(t *testing.T, cache string, ago time.Duration) {
	t.Helper()
	stamp := []byte(time.Now().Add(-ago).UTC().Format(time.RFC3339))
	restamped := 0
	acceptance.MustDo(t, filepath.WalkDir(filepath.Join(cache, "workflow-ref-exists"), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		restamped++
		return os.WriteFile(path, stamp, 0o600)
	}))
	if restamped != len(verifiedCalls) {
		t.Fatalf("the cache remembers %d calls, want %d", restamped, len(verifiedCalls))
	}
}

// ownCache is a fitness cache folder of one test's own. It links to all the
// environment's cache holds, so nothing installs again, and it remembers no call.
func ownCache(t *testing.T) string {
	t.Helper()
	acceptance.Installer(t)
	shared, cache := os.Getenv("FITNESS_CACHE_DIR"), t.TempDir()
	entries, err := os.ReadDir(shared)
	acceptance.MustDo(t, err)
	for _, e := range entries {
		if e.Name() != "workflow-ref-exists" {
			acceptance.MustDo(t, os.Symlink(filepath.Join(shared, e.Name()), filepath.Join(cache, e.Name())))
		}
	}
	return cache
}
