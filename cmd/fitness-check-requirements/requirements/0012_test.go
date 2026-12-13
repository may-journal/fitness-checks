package requirements

import (
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

// commandRepo is a Go repo whose requirements check runs command as its test command.
func commandRepo(t *testing.T, command string) string {
	t.Helper()
	rc := `{"policy": "external", "checks": ["requirements"], "requirements": {"testCommand": "` + command + `"}}` + "\n"
	return acceptance.Example(t, "happyRepo", acceptance.With(acceptance.GoRepo(), map[string]string{".fitnessrc.json": rc}))
}

func Test0012_1(t *testing.T) {
	t.Parallel()
	t.Run("0012.1.1 a mapped repo runs the test command", func(t *testing.T) {
		t.Parallel()
		out, code := acceptance.Fitness(t, commandRepo(t, "echo '--- FAIL: Ran'; exit 1"), nil, "requirements")
		acceptance.Sees(t, out, code, 1, "--- FAIL: Ran")
	})
	t.Run("0012.1.2 a passing test command passes", func(t *testing.T) {
		t.Parallel()
		out, code := acceptance.Fitness(t, commandRepo(t, "true"), nil, "requirements")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("0012.1.3 a failing test command fails naming each failed test", func(t *testing.T) {
		t.Parallel()
		out, code := acceptance.Fitness(t, commandRepo(t, "echo '--- FAIL: Test0001_1 (0.00s)'; echo '--- FAIL: Test0001_2 (0.00s)'; exit 1"), nil, "requirements")
		acceptance.Sees(t, out, code, 1, "--- FAIL: Test0001_1")
		acceptance.Sees(t, out, code, 1, "--- FAIL: Test0001_2")
	})
	t.Run("0012.1.4 Actions and the commit hook do not run the command", func(t *testing.T) {
		t.Parallel()
		repo := commandRepo(t, "echo '--- FAIL: Test0001_1'; exit 1")
		out, code := acceptance.Fitness(t, repo, []string{"GITHUB_ACTIONS=true"}, "requirements")
		acceptance.Sees(t, out, code, 0, "requirement tests did not run (GitHub Actions cannot run the app)")
		out, code = acceptance.Fitness(t, repo, []string{"FITNESS_INTERNAL_HOOK=pre-commit"}, "requirements")
		acceptance.Sees(t, out, code, 0, "requirement tests did not run (the commit hook leaves the suite to a push)")
	})
}
