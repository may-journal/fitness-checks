package requirements

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

func TestMain(m *testing.M) {
	acceptance.Main(m)
}

// broken is adder.go with a call to a function that does not exist.
const broken = "package adder\n\n// Add returns the sum of a and b.\nfunc Add(a, b int) int {\n\treturn a + missing(b)\n}\n"

// badWorkflow is a workflow whose mapping YAML cannot parse.
const badWorkflow = "on: push\njobs:\n  build:\n    runs-on: [ubuntu-latest\n"

// compileRepo is a Go repo that runs only compile-in-hooks, with compile set
// to the given keys.
func compileRepo(t *testing.T, compile string) string {
	t.Helper()
	rc := `{"policy": "external", "checks": ["compile-in-hooks"], "compile": {` + compile + `}}` + "\n"
	return acceptance.Example(t, "happyRepo", acceptance.With(acceptance.GoRepo(), map[string]string{".fitnessrc.json": rc}))
}

// hooked is compileRepo with fitness's git hooks installed and an empty origin.
func hooked(t *testing.T, compile string) string {
	t.Helper()
	repo := compileRepo(t, compile)
	cmd := exec.Command(acceptance.Installer(t), "--install-hook")
	cmd.Dir, cmd.Env = repo, acceptance.UserEnv()
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("--install-hook: %v\n%s", err, out)
	}
	acceptance.Remote(t, repo)
	return repo
}

// commit stages files in repo and commits them through the hooks.
func commit(t *testing.T, repo string, files map[string]string) (string, int) {
	t.Helper()
	acceptance.Write(t, repo, files)
	acceptance.Git(t, repo, "add", "-A")
	return acceptance.User(t, repo, nil, "commit", "-m", "feat(adder): add more")
}

// atHook runs compile-in-hooks as the named hook runs it.
func atHook(t *testing.T, repo, hook string) (string, int) {
	t.Helper()
	return acceptance.Fitness(t, repo, []string{"FITNESS_INTERNAL_HOOK=" + hook}, "compile-in-hooks")
}

func Test0001_1(t *testing.T) {
	t.Parallel()
	t.Run("0001.1.1 a commit that does not compile is blocked naming the first errors", func(t *testing.T) {
		t.Parallel()
		repo := hooked(t, "")
		out, code := commit(t, repo, map[string]string{"adder.go": broken})
		acceptance.Sees(t, out, code, 1, "Debug build: ./adder.go:5:13: undefined: missing")
	})
	t.Run("0001.1.2 a commit that compiles goes through", func(t *testing.T) {
		t.Parallel()
		repo := hooked(t, "")
		out, code := commit(t, repo, map[string]string{"adder.go": strings.Replace(broken, "missing(b)", "b", 1)})
		acceptance.Sees(t, out, code, 0, "feat(adder): add more")
	})
}

func Test0001_2(t *testing.T) {
	t.Parallel()
	t.Run("0001.2.1 the commit hook leaves the Release build to a push", func(t *testing.T) {
		t.Parallel()
		repo := compileRepo(t, `"release": "echo 'error: release only'; exit 1"`)
		out, code := atHook(t, repo, "pre-commit")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("0001.2.2 the push hook fails naming the Release build", func(t *testing.T) {
		t.Parallel()
		repo := compileRepo(t, `"release": "echo 'error: release only'; exit 1"`)
		out, code := atHook(t, repo, "pre-push")
		acceptance.Sees(t, out, code, 1, "Release build: error: release only")
	})
}

// workflowRepo is compileRepo with a workflow that is not valid YAML.
func workflowRepo(t *testing.T) string {
	t.Helper()
	repo := compileRepo(t, "")
	acceptance.Commit(t, repo, map[string]string{".github/workflows/ci.yml": badWorkflow}, "ci(build): add workflow")
	return repo
}

func Test0001_3(t *testing.T) {
	t.Parallel()
	t.Run("0001.3.1 the push hook fails naming a workflow that is not valid YAML", func(t *testing.T) {
		t.Parallel()
		out, code := atHook(t, workflowRepo(t), "pre-push")
		acceptance.Sees(t, out, code, 1, "Workflow parse: .github/workflows/ci.yml: yaml:")
	})
	t.Run("0001.3.2 the commit hook leaves the workflow parse to a push", func(t *testing.T) {
		t.Parallel()
		out, code := atHook(t, workflowRepo(t), "pre-commit")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
}

func Test0001_4(t *testing.T) {
	t.Parallel()
	t.Run("0001.4 a repo's own debug command runs instead of the default", func(t *testing.T) {
		t.Parallel()
		repo := compileRepo(t, `"debug": "echo 'main.c:3: error: own build ran'; exit 1"`)
		acceptance.Write(t, repo, map[string]string{"adder.go": broken})
		out, code := atHook(t, repo, "pre-commit")
		acceptance.Sees(t, out, code, 1, "Debug build: main.c:3: error: own build ran")
		if strings.Contains(out, "undefined: missing") {
			t.Errorf("the default go build ran beside the repo's own command:\n%s", out)
		}
	})
}

func Test0001_5(t *testing.T) {
	t.Parallel()
	t.Run("0001.5 a build with fourteen errors names the first ten and the command for the rest", func(t *testing.T) {
		t.Parallel()
		many := ""
		for i := 1; i <= 14; i++ {
			many += fmt.Sprintf("echo 'app.ts(%d,1): error TS2304: Cannot find name x%d.'\n", i, i)
		}
		repo := compileRepo(t, `"debug": "sh build.sh"`)
		acceptance.Commit(t, repo, map[string]string{"build.sh": many + "exit 2\n"}, "build(app): add build")
		out, code := atHook(t, repo, "pre-commit")
		acceptance.Sees(t, out, code, 1, "Debug build: app.ts(10,1): error TS2304", "Debug build: 4 more errors; run `sh build.sh` to see them all")
		if strings.Contains(out, "app.ts(11,1)") {
			t.Errorf("the check named more than the first ten errors:\n%s", out)
		}
	})
}

func Test0001_6(t *testing.T) {
	t.Parallel()
	t.Run("0001.6 GitHub Actions builds nothing and still parses the workflows", func(t *testing.T) {
		t.Parallel()
		repo := compileRepo(t, "")
		acceptance.Commit(t, repo, map[string]string{"adder.go": broken, ".github/workflows/ci.yml": badWorkflow}, "ci(build): add workflow")
		out, code := acceptance.Fitness(t, repo, []string{"GITHUB_ACTIONS=true"}, "compile-in-hooks")
		acceptance.Sees(t, out, code, 1, "builds did not run (GitHub Actions builds in the repo's own workflows)", "Workflow parse: .github/workflows/ci.yml")
		if strings.Contains(out, "undefined: missing") {
			t.Errorf("GitHub Actions ran the build:\n%s", out)
		}
	})
}
