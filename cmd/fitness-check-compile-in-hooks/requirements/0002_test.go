// cspell:ignore gradlew SDKROOT

package requirements

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

// init lets the test binary answer as the build tools these cases stand in
// for, before TestMain runs.
func init() {
	acceptance.ServeStandIns([]string{"xcodegen", "xcodebuild", "gradlew", "mvn"})
}

// folderRepo is a repo holding files that runs only compile-in-hooks with no
// compile key.
func folderRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	rc := `{"policy": "external", "checks": ["compile-in-hooks"]}` + "\n"
	return acceptance.Example(t, "happyRepo", acceptance.With(files, map[string]string{".fitnessrc.json": rc}))
}

// asHook runs compile-in-hooks as hook runs it, with env added.
func asHook(t *testing.T, repo, hook string, env ...string) (string, int) {
	t.Helper()
	return acceptance.Fitness(t, repo, append([]string{"FITNESS_INTERNAL_HOOK=" + hook}, env...), "compile-in-hooks")
}

// needs skips a case whose fixture runs a real tool the machine lacks.
func needs(t *testing.T, program string) {
	t.Helper()
	if _, err := exec.LookPath(program); err != nil {
		t.Skipf("%s is not installed", program)
	}
}

// packageJSON is a package.json whose scripts each echo a compile error
// naming themselves and fail.
func packageJSON(scripts ...string) string {
	entries := make([]string, len(scripts))
	for i, s := range scripts {
		entries[i] = fmt.Sprintf(`"%s": "echo 'app.ts(1,1): error TS2304: %s ran' && exit 1"`, s, s)
	}
	return `{"private": true, "scripts": {` + strings.Join(entries, ", ") + "}}\n"
}

func Test0002_1(t *testing.T) {
	t.Parallel()
	t.Run("0002.1.1 a typecheck script runs with npm before the build script", func(t *testing.T) {
		t.Parallel()
		needs(t, "npm")
		repo := folderRepo(t, map[string]string{"package.json": packageJSON("build", "typecheck")})
		out, code := asHook(t, repo, "pre-commit")
		acceptance.Sees(t, out, code, 1, "Debug build: app.ts(1,1): error TS2304: typecheck ran")
		if strings.Contains(out, "build ran") {
			t.Errorf("the build script ran beside the typecheck script:\n%s", out)
		}
	})
	t.Run("0002.1.2 a yarn lockfile names yarn, which the hook says is not installed", func(t *testing.T) {
		t.Parallel()
		repo := folderRepo(t, map[string]string{"package.json": packageJSON("build"), "yarn.lock": "\n"})
		out, code := asHook(t, repo, "pre-commit", acceptance.PathWithout(t, "yarn"))
		acceptance.ShowsInfo(t, out, code, "compile-in-hooks", "Debug build did not run (yarn is not installed): yarn run build")
	})
	t.Run("0002.1.3 a package.json with neither script falls back to tsc", func(t *testing.T) {
		t.Parallel()
		repo := folderRepo(t, map[string]string{"package.json": packageJSON("lint"), "tsconfig.json": "{}\n"})
		out, code := asHook(t, repo, "pre-commit")
		acceptance.ShowsInfo(t, out, code, "compile-in-hooks", "Debug build did not run (tsc is not installed; run npm install): node_modules/.bin/tsc --noEmit")
	})
	t.Run("0002.1.4 a Makefile build target runs instead of the language defaults", func(t *testing.T) {
		t.Parallel()
		needs(t, "make")
		makefile := ".PHONY: build\nbuild:\n\t@echo 'main.c:1: error: make build ran'; exit 1\n"
		repo := folderRepo(t, acceptance.With(acceptance.GoRepo(), map[string]string{"Makefile": makefile, "adder.go": broken}))
		out, code := asHook(t, repo, "pre-commit")
		acceptance.Sees(t, out, code, 1, "Debug build: main.c:1: error: make build ran")
		if strings.Contains(out, "undefined: missing") {
			t.Errorf("the default go build ran beside make build:\n%s", out)
		}
	})
}

// standInRun runs compile-in-hooks as hook runs it on a repo holding files,
// with the named build tools answering saved responses.
func standInRun(t *testing.T, hook string, files map[string]string, saved map[string][]acceptance.Response) (acceptance.Replays, string, int) {
	t.Helper()
	repo := folderRepo(t, files)
	rp := acceptance.StandIn(t, saved)
	if _, ok := saved["gradlew"]; ok {
		acceptance.JavaWrapper(t, repo, "gradlew")
	}
	out, code := asHook(t, repo, hook, rp.Env...)
	return rp, out, code
}

// pom is a Maven build with no dependencies.
var pom = map[string]string{"pom.xml": acceptance.JavaPom("")}

func Test0002_2(t *testing.T) {
	t.Parallel()
	t.Run("0002.2.1 XcodeGen generates the project once before the Xcode builds", func(t *testing.T) {
		t.Parallel()
		rp, out, code := standInRun(t, "pre-push", map[string]string{"project.yml": "name: App\n"}, map[string][]acceptance.Response{
			"xcodegen": {{Match: []string{"generate"}, Files: map[string]string{"App.xcodeproj/project.pbxproj": "SDKROOT = macosx;\n"}}},
			"xcodebuild": {
				{Match: []string{"-project App.xcodeproj", "-configuration Debug"}, Stdout: "App.swift:1:1: error: xcode build ran\n", Exit: 65},
				{Match: []string{"-project App.xcodeproj", "-configuration Release"}},
			},
		})
		acceptance.Sees(t, out, code, 1, "Debug build: App.swift:1:1: error: xcode build ran")
		if n := rp.Count("xcodegen", "generate"); n != 1 || !rp.Called("xcodebuild", "-configuration Release") {
			t.Errorf("xcodegen generate ran %d times, want once before both builds:\n%s", n, out)
		}
	})
	t.Run("0002.2.2 a missing xcodegen is named at push", func(t *testing.T) {
		t.Parallel()
		repo := folderRepo(t, map[string]string{"project.yml": "name: App\n"})
		out, code := asHook(t, repo, "pre-push", acceptance.PathWithout(t, "xcodegen"))
		acceptance.ShowsInfo(t, out, code, "compile-in-hooks", "Debug build did not run (xcodegen is not installed): xcodegen generate")
	})
	t.Run("0002.2.3 a Gradle wrapper builds the classes", func(t *testing.T) {
		t.Parallel()
		_, out, code := standInRun(t, "pre-commit", map[string]string{"build.gradle": "plugins { id 'java' }\n"}, map[string][]acceptance.Response{
			"gradlew": {{Match: []string{"classes"}, Stdout: "App.java:1: error: gradle classes ran\n", Exit: 1}},
		})
		acceptance.Sees(t, out, code, 1, "Debug build: App.java:1: error: gradle classes ran")
	})
	t.Run("0002.2.4 a pom.xml compiles offline with Maven", func(t *testing.T) {
		t.Parallel()
		failed := "[ERROR] /repo/src/main/java/App.java:[1,8] cannot find symbol\n[ERROR] -> [Help 1]\n"
		rp, out, code := standInRun(t, "pre-commit", pom, map[string][]acceptance.Response{"mvn": {{Match: []string{"-q -o compile"}, Stdout: failed, Exit: 1}}})
		acceptance.Sees(t, out, code, 1, "Debug build: [ERROR] /repo/src/main/java/App.java:[1,8] cannot find symbol")
		if calls := rp.Calls("mvn"); len(calls) != 1 || calls[0] != "-q -o compile" || strings.Contains(out, "[Help 1]") {
			t.Errorf("mvn calls = %q, want one offline compile naming only its error:\n%s", calls, out)
		}
	})
	t.Run("0002.2.5 Maven compiles online when offline mode finds no cache", func(t *testing.T) {
		t.Parallel()
		offline := "[ERROR] Cannot access central in offline mode and the artifact has not been downloaded from it before.\n"
		rp, out, code := standInRun(t, "pre-commit", pom, map[string][]acceptance.Response{"mvn": {
			{Match: []string{"-q -o compile"}, Stdout: offline, Exit: 1},
			{Match: []string{"-q compile"}},
		}})
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		if !rp.Called("mvn", "-q compile") {
			t.Errorf("mvn calls = %q, want an online compile after the offline one", rp.Calls("mvn"))
		}
	})
	t.Run("0002.2.6 a repo no default fits shows info naming compile.debug", func(t *testing.T) {
		t.Parallel()
		out, code := asHook(t, folderRepo(t, map[string]string{"main.rs": "fn main() {}\n"}), "pre-commit")
		acceptance.ShowsInfo(t, out, code, "compile-in-hooks", "no Debug build ran", "set compile.debug in .fitnessrc.json")
	})
	t.Run("0002.2.7 a repo of docs with no code passes with no note", func(t *testing.T) {
		t.Parallel()
		out, code := asHook(t, folderRepo(t, nil), "pre-commit")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		if strings.Contains(out, "no Debug build ran") {
			t.Errorf("a repo with no code got the no-build note:\n%s", out)
		}
	})
}
