// cspell:ignore SDKROOT

package requirements

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

// twoPackages is a repo whose packages a and b each hold a Makefile. Each
// build fails naming its package, so the output shows which ran.
func twoPackages(t *testing.T) string {
	t.Helper()
	makefile := func(name string) string {
		return ".PHONY: build\nbuild:\n\t@echo 'main.c:1: error: " + name + " built'; exit 1\n"
	}
	rc := `{"policy": "external", "checks": ["compile-in-hooks"], "packages": ["a", "b"]}` + "\n"
	return acceptance.Example(t, "happyRepo", map[string]string{
		".fitnessrc.json": rc,
		"a/Makefile":      makefile("a"), "a/main.c": "int main(void) { return 0; }\n",
		"b/Makefile": makefile("b"), "b/main.c": "int main(void) { return 0; }\n",
	})
}

// staging writes files into repo and stages them, as a commit does.
func staging(t *testing.T, repo string, files map[string]string) {
	t.Helper()
	acceptance.Write(t, repo, files)
	acceptance.Git(t, repo, "add", "-A")
}

// builtOnly asserts out names a's build and not b's.
func builtOnly(t *testing.T, out string, code int) {
	t.Helper()
	acceptance.Sees(t, out, code, 1, "a: main.c:1: error: a built")
	if strings.Contains(out, "b built") {
		t.Errorf("the hook built package b, which the change leaves alone:\n%s", out)
	}
}

func Test0003_1(t *testing.T) {
	t.Parallel()
	t.Run("0003.1.1 a staged change to one package builds only that package", func(t *testing.T) {
		t.Parallel()
		needs(t, "make")
		repo := twoPackages(t)
		staging(t, repo, map[string]string{"a/main.c": "int main(void) { return 1; }\n"})
		out, code := asHook(t, repo, "pre-commit")
		builtOnly(t, out, code)
	})
	t.Run("0003.1.2 a staged change to .fitnessrc.json builds every package", func(t *testing.T) {
		t.Parallel()
		needs(t, "make")
		repo := twoPackages(t)
		rc := `{"policy": "external", "checks": ["compile-in-hooks"], "packages": ["a", "b"], "compile": {}}` + "\n"
		staging(t, repo, map[string]string{".fitnessrc.json": rc})
		out, code := asHook(t, repo, "pre-commit")
		acceptance.Sees(t, out, code, 1, "a: main.c:1: error: a built", "b: main.c:1: error: b built")
	})
	t.Run("0003.1.3 a push of a change to one package builds only that package", func(t *testing.T) {
		t.Parallel()
		needs(t, "make")
		repo := twoPackages(t)
		acceptance.Remote(t, repo)
		acceptance.Git(t, repo, "push", "-q", "-u", "origin", "HEAD")
		acceptance.Commit(t, repo, map[string]string{"a/main.c": "int main(void) { return 1; }\n"}, "fix(a): return one")
		out, code := asHook(t, repo, "pre-push")
		builtOnly(t, out, code)
	})
	t.Run("0003.1.4 a staged file no build reads builds nothing", func(t *testing.T) {
		t.Parallel()
		repo := twoPackages(t)
		staging(t, repo, map[string]string{".pre-commit-config.yaml": "repos: []\n"})
		out, code := asHook(t, repo, "pre-commit")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		if strings.Contains(out, " built") {
			t.Errorf("the hook built a package the change leaves alone:\n%s", out)
		}
	})
}

// slowRepo has a one second commit cap. Its Debug build starts
// a process that writes late.txt after three seconds, then fails.
func slowRepo(t *testing.T) string {
	t.Helper()
	debug := `(sleep 3; touch late.txt) & wait; echo 'main.c:1: error: slow build'; exit 1`
	return compileRepo(t, `"commitSeconds": 1, "debug": "`+debug+`"`)
}

func Test0003_2(t *testing.T) {
	t.Parallel()
	t.Run("0003.2.1 a commit build past the cap stops with its processes and names the push hook", func(t *testing.T) {
		t.Parallel()
		repo := slowRepo(t)
		out, code := asHook(t, repo, "pre-commit")
		acceptance.ShowsInfo(t, out, code, "compile-in-hooks", "Debug build took over 1 seconds, so the commit hook stopped it; the push hook builds it")
		time.Sleep(3 * time.Second)
		if _, err := os.Stat(filepath.Join(repo, "late.txt")); err == nil {
			t.Errorf("a process the stopped build started kept running")
		}
	})
	t.Run("0003.2.2 a push build past the cap still fails naming its error", func(t *testing.T) {
		t.Parallel()
		out, code := asHook(t, slowRepo(t), "pre-push")
		acceptance.Sees(t, out, code, 1, "Debug build: main.c:1: error: slow build")
	})
}

// xcodeRepo is a repo holding an Xcode project for macOS.
var xcodeRepo = map[string]string{"App.xcodeproj/project.pbxproj": "SDKROOT = macosx;\n"}

// xcodeAnswers are xcodebuild's saved answers: both builds pass.
var xcodeAnswers = map[string][]acceptance.Response{"xcodebuild": {{Match: []string{"-project App.xcodeproj"}}}}

func Test0003_3(t *testing.T) {
	t.Parallel()
	t.Run("0003.3.1 the commit hook leaves the Xcode build to the push hook", func(t *testing.T) {
		t.Parallel()
		rp, out, code := standInRun(t, "pre-commit", xcodeRepo, xcodeAnswers)
		acceptance.ShowsInfo(t, out, code, "compile-in-hooks", "Debug build did not run (the push hook builds the Xcode project)")
		if calls := rp.Calls("xcodebuild"); len(calls) > 0 {
			t.Errorf("the commit hook ran xcodebuild: %q", calls)
		}
	})
	t.Run("0003.3.2 the push hook runs the Xcode Debug and Release builds", func(t *testing.T) {
		t.Parallel()
		rp, out, code := standInRun(t, "pre-push", xcodeRepo, xcodeAnswers)
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		if !rp.Called("xcodebuild", "-configuration Debug") || !rp.Called("xcodebuild", "-configuration Release") {
			t.Errorf("xcodebuild calls = %q, want a Debug and a Release build", rp.Calls("xcodebuild"))
		}
	})
}
