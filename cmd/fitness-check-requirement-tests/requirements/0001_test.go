package requirements

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

// commandRepo is a Go repo whose requirement-tests check runs command as its test command.
func commandRepo(t *testing.T, command string) string {
	t.Helper()
	rc := `{"policy": "external", "checks": ["requirements", "requirement-tests"], "requirements": {"testCommand": "` + command + `"}}` + "\n"
	return acceptance.Example(t, "happyRepo", acceptance.With(acceptance.GoRepo(), map[string]string{".fitnessrc.json": rc}))
}

func Test0001_1(t *testing.T) {
	t.Parallel()
	t.Run("0001.1.1 the check runs the test command with sh from the repo root", func(t *testing.T) {
		t.Parallel()
		repo := commandRepo(t, "test -f go.mod && touch ran")
		out, code := acceptance.Fitness(t, repo, nil, "requirement-tests")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		if _, err := os.Stat(filepath.Join(repo, "ran")); err != nil {
			t.Errorf("fitness requirement-tests did not run the test command\n%s", out)
		}
	})
	t.Run("0001.1.2 a passing test command passes", func(t *testing.T) {
		t.Parallel()
		out, code := acceptance.Fitness(t, commandRepo(t, "true"), nil, "requirement-tests")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("0001.1.3 a failing test command fails naming each failed test", func(t *testing.T) {
		t.Parallel()
		out, code := acceptance.Fitness(t, commandRepo(t, "echo '--- FAIL: Test0001_1 (0.00s)'; echo '--- FAIL: Test0001_2 (0.00s)'; exit 1"), nil, "requirement-tests")
		acceptance.Sees(t, out, code, 1, "--- FAIL: Test0001_1")
		acceptance.Sees(t, out, code, 1, "--- FAIL: Test0001_2")
	})
	t.Run("0001.1.4 Actions and the commit hook do not run the command", func(t *testing.T) {
		t.Parallel()
		repo := commandRepo(t, "echo '--- FAIL: Test0001_1'; exit 1")
		out, code := acceptance.Fitness(t, repo, []string{"GITHUB_ACTIONS=true"}, "requirement-tests")
		acceptance.Sees(t, out, code, 0, "requirement tests did not run (GitHub Actions cannot run the app)")
		out, code = acceptance.Fitness(t, repo, []string{"FITNESS_INTERNAL_HOOK=pre-commit"}, "requirement-tests")
		acceptance.Sees(t, out, code, 0, "requirement tests did not run (the commit hook leaves the suite to a push)")
	})
}

func Test0001_2(t *testing.T) {
	t.Parallel()
	t.Run("0001.2.1 explain names the tests stage", func(t *testing.T) {
		t.Parallel()
		out, code := acceptance.Fitness(t, commandRepo(t, "true"), nil, "explain", "requirement-tests")
		acceptance.Sees(t, out, code, 0, "Stage: tests")
	})
	t.Run("0001.2.2 requirements alone does not run the command", func(t *testing.T) {
		t.Parallel()
		repo := commandRepo(t, "touch ran")
		out, code := acceptance.Fitness(t, repo, nil, "requirements")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		if _, err := os.Stat(filepath.Join(repo, "ran")); err == nil {
			t.Errorf("fitness requirements ran the test command\n%s", out)
		}
		out, code = acceptance.Fitness(t, repo, nil, "requirement-tests")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		if _, err := os.Stat(filepath.Join(repo, "ran")); err != nil {
			t.Errorf("fitness requirement-tests did not run the test command\n%s", out)
		}
	})
}
