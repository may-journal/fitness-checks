// Package requirements proves the fix-has-failing-test check's
// docs/requirements as a user meets them. Each test runs the installer at
// FITNESS_INSTALL on a Go or JavaScript repo whose PR fixes a bug. A stand-in
// gh reads the PR. The JavaScript repo runs node's own test runner, which
// needs no install.
package requirements

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

// TestMain lets this test binary stand in for gh, which reads the PR, and
// for go, whose calls a test counts.
func TestMain(m *testing.M) {
	acceptance.Main(m, "gh", "go")
}

// The adder before and after the PR's fix: the base subtracts.
const (
	buggy = "package adder\n\n// Add returns the sum of a and b.\nfunc Add(a, b int) int {\n\treturn a - b\n}\n"
	fixed = "package adder\n\n// Add returns the sum of a and b.\nfunc Add(a, b int) int {\n\treturn a + b\n}\n"
)

// testFile is an adder_test.go holding the given test functions.
func testFile(funcs ...string) string {
	src := "package adder\n\nimport \"testing\"\n"
	for _, f := range funcs {
		src += "\n" + f
	}
	return src
}

// The PR's tests: sums catches the bug, runs passes either way, broken fails
// either way, and doubles needs Double, which the base lacks.
const (
	sums    = "func TestAddSums(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"2 + 3 is not 5\")\n\t}\n}\n"
	runs    = "func TestAddRuns(t *testing.T) {\n\t_ = Add(2, 3)\n}\n"
	broken  = "func TestAddBroken(t *testing.T) {\n\tt.Fatal(\"never passes\")\n}\n"
	doubles = "func TestDouble(t *testing.T) {\n\tif Double(2) != 4 {\n\t\tt.Fatal(\"2 doubled is not 4\")\n\t}\n}\n"
	double  = "package adder\n\n// Double returns twice a.\nfunc Double(a int) int {\n\treturn Add(a, a)\n}\n"
)

// pull is a repo whose main holds the buggy adder and whose PR branch commits
// files on top.
func pull(t *testing.T, files map[string]string) string {
	t.Helper()
	repo := acceptance.Example(t, "happyRepo", acceptance.With(acceptance.GoRepo(), map[string]string{"adder.go": buggy}))
	acceptance.Git(t, repo, "update-ref", "refs/remotes/origin/main", "HEAD")
	acceptance.Commit(t, repo, files, "fix(adder): add instead of subtract")
	return repo
}

// fixing is a PR that fixes Add and adds the given tests.
func fixing(t *testing.T, funcs ...string) string {
	t.Helper()
	return pull(t, map[string]string{"adder.go": fixed, "adder_test.go": testFile(funcs...)})
}

// judged runs the check on repo as PR 41 of may-journal/app, whose title and
// description gh prints.
func judged(t *testing.T, repo, title, body string) (string, int, acceptance.Replays) {
	t.Helper()
	pr, _ := json.Marshal(map[string]string{"title": title, "body": body, "base": "main"})
	rp := acceptance.StandIn(t, map[string][]acceptance.Response{"gh": {
		{Match: []string{"repos/may-journal/app/pulls/41"}, Stdout: string(pr) + "\n"},
	}})
	out, code := acceptance.Fitness(t, repo, rp.Env, "fix-has-failing-test", "--pr", "may-journal/app#41")
	return out, code, rp
}

// fixTitle is a fix PR's title.
const fixTitle = "fix(adder): add instead of subtract"

func Test0001_1(t *testing.T) {
	t.Parallel()
	t.Run("0001.1.1 a test that fails on the base and passes on the head passes", func(t *testing.T) {
		t.Parallel()
		out, code, _ := judged(t, fixing(t, sums, runs), fixTitle, "")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("0001.1.2 tests that all pass on the base fail naming each", func(t *testing.T) {
		t.Parallel()
		out, code, _ := judged(t, fixing(t, runs), fixTitle, "")
		acceptance.Sees(t, out, code, 1, "fix PR may-journal/app#41 has no test that fails on base commit", "`TestAddRuns` passed")
	})
	t.Run("0001.1.3 a test that fails on the head fails naming it", func(t *testing.T) {
		t.Parallel()
		out, code, _ := judged(t, fixing(t, sums, broken), fixTitle, "")
		acceptance.Sees(t, out, code, 1, "changes `TestAddBroken` in adder_test.go, which failed on this branch")
	})
	t.Run("0001.1.4 a test that does not build on the base fails", func(t *testing.T) {
		t.Parallel()
		repo := pull(t, map[string]string{"adder.go": fixed, "double.go": double, "adder_test.go": testFile(doubles)})
		out, code, _ := judged(t, repo, fixTitle, "")
		acceptance.Sees(t, out, code, 1, "`TestDouble` did not build or run")
	})
}

func Test0001_2(t *testing.T) {
	t.Parallel()
	t.Run("0001.2 a fix PR with no test the check can run fails naming the PR, the key and the opt-out", func(t *testing.T) {
		t.Parallel()
		ways := "add or change a test that fails without the fix, which `go test` or `requirements.testCommand` runs, or write `No failing test: <reason>` in the PR description"
		out, code, _ := judged(t, pull(t, map[string]string{"adder.go": fixed}), fixTitle, "")
		acceptance.Sees(t, out, code, 1, "fix PR may-journal/app#41 adds or changes no test", ways)
		unset := scriptPull(t, "{}\n", map[string]string{"adder.js": fixedScript, "adder.test.js": scriptTests(scriptSums)})
		out, code, _ = judged(t, unset, fixTitle, "")
		acceptance.Sees(t, out, code, 1, "changes `0001.1` in adder.test.js, but the repo sets no `requirements.testCommand` to run it", ways)
		out, code, _ = judged(t, pythonPull(t), fixTitle, "")
		acceptance.Sees(t, out, code, 1, "is in a repo in no language whose tests the check reads", ways)
	})
}

// pythonPull is a Python repo, a language the check reads no tests of,
// whose PR fixes add and adds its test.
func pythonPull(t *testing.T) string {
	t.Helper()
	repo := acceptance.Example(t, "happyRepo", map[string]string{"adder.py": "def add(a, b):\n    return a - b\n"})
	acceptance.Git(t, repo, "update-ref", "refs/remotes/origin/main", "HEAD")
	acceptance.Commit(t, repo, map[string]string{"adder.py": "def add(a, b):\n    return a + b\n", "test_adder.py": "from adder import add\n\n\ndef test_add():\n    assert add(2, 3) == 5\n"}, "fix(adder): add instead of subtract")
	return repo
}

func Test0001_3(t *testing.T) {
	t.Parallel()
	t.Run("0001.3.1 a description saying why no test can show the bug passes", func(t *testing.T) {
		t.Parallel()
		out, code, _ := judged(t, pull(t, map[string]string{"adder.go": fixed}), fixTitle, "Fixes the sum.\n\nNo failing test: the build broke, no test runs.\n")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("0001.3.2 an opt-out with no reason fails", func(t *testing.T) {
		t.Parallel()
		out, code, _ := judged(t, pull(t, map[string]string{"adder.go": fixed}), fixTitle, "No failing test:\nFixes the sum.\n")
		acceptance.Sees(t, out, code, 1, "adds or changes no test")
	})
}

func Test0001_4(t *testing.T) {
	t.Parallel()
	t.Run("0001.4 a PR that is no fix passes without running a test", func(t *testing.T) {
		t.Parallel()
		rp := acceptance.StandIn(t, map[string][]acceptance.Response{"gh": {
			{Match: []string{"repos/may-journal/app/pulls/41"}, Stdout: `{"title":"feat(adder): add Sum","body":"","base":"main"}` + "\n"},
		}, "go": nil})
		out, code := acceptance.Fitness(t, pull(t, map[string]string{"adder.go": fixed}), rp.Env, "fix-has-failing-test", "--pr", "may-journal/app#41")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		if calls := rp.Calls("go"); len(calls) > 0 {
			t.Errorf("the check ran go on a PR that is no fix: %q", calls)
		}
	})
}

func Test0001_5(t *testing.T) {
	t.Parallel()
	t.Run("0001.5 a run with no PR passes", func(t *testing.T) {
		t.Parallel()
		repo := acceptance.Example(t, "happyRepo", acceptance.GoRepo())
		out, code := acceptance.Fitness(t, repo, nil, "fix-has-failing-test")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
}

// The script adder before and after the PR's fix, and the node_modules
// package its tests load, which git ignores as an install does.
const (
	buggyScript = "export function add(a, b) {\n  return a - b;\n}\n"
	fixedScript = "export function add(a, b) {\n  return a + b;\n}\n"
	installed   = "export { equal } from \"node:assert/strict\";\n"
)

// scriptRepo is a JavaScript repo whose main holds the buggy adder and its
// installed check package, with config as its .fitnessrc.json.
func scriptRepo(config string) map[string]string {
	return map[string]string{
		"package.json":                      `{"name":"adder","private":true,"type":"module"}` + "\n",
		".gitignore":                        "node_modules/\n",
		"node_modules/asserts/package.json": `{"name":"asserts","type":"module","main":"index.js"}` + "\n",
		"node_modules/asserts/index.js":     installed,
		".fitnessrc.json":                   config,
		"adder.js":                          buggyScript,
	}
}

// runByNode sets node's test runner as the repo's test command.
const runByNode = `{"requirements":{"testCommand":"node --test"}}` + "\n"

// scriptTests is an adder.test.js holding the given tests.
func scriptTests(tests ...string) string {
	src := "import { test } from \"node:test\";\nimport { equal } from \"asserts\";\nimport { add } from \"./adder.js\";\n"
	for _, t := range tests {
		src += "\n" + t
	}
	return src
}

// The PR's script tests: scriptSums catches the bug and scriptRuns passes
// either way; scriptBroken always fails and scriptDoubles needs double.js.
const (
	scriptSums    = "test(\"0001.1 adds two numbers\", () => {\n  equal(add(2, 3), 5);\n});\n"
	scriptRuns    = "test(\"0001.1 adds two numbers\", () => {\n  add(2, 3);\n});\n"
	scriptBroken  = "test(\"0001.2 never passes\", () => {\n  equal(1, 2);\n});\n"
	scriptDoubles = "import { test } from \"node:test\";\nimport { equal } from \"asserts\";\nimport { double } from \"./double.js\";\n\ntest(\"0001.3 doubles\", () => {\n  equal(double(2), 4);\n});\n"
	scriptDouble  = "import { add } from \"./adder.js\";\n\nexport function double(a) {\n  return add(a, a);\n}\n"
)

// scriptPull is a JavaScript repo set up by config whose PR branch commits
// files on top.
func scriptPull(t *testing.T, config string, files map[string]string) string {
	t.Helper()
	repo := acceptance.Example(t, "happyRepo", scriptRepo(config))
	acceptance.Git(t, repo, "update-ref", "refs/remotes/origin/main", "HEAD")
	acceptance.Commit(t, repo, files, "fix(adder): add instead of subtract")
	return repo
}

// scriptFixing is a JavaScript PR that fixes add and adds the given tests.
func scriptFixing(t *testing.T, tests ...string) string {
	t.Helper()
	return scriptPull(t, runByNode, map[string]string{"adder.js": fixedScript, "adder.test.js": scriptTests(tests...)})
}

func Test0001_6(t *testing.T) {
	t.Parallel()
	t.Run("0001.6.1 a script test that fails on the base and passes on the head passes", func(t *testing.T) {
		t.Parallel()
		out, code, _ := judged(t, scriptFixing(t, scriptSums), fixTitle, "")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("0001.6.2 a script test that passes on the base fails naming its ID as passed", func(t *testing.T) {
		t.Parallel()
		out, code, _ := judged(t, scriptFixing(t, scriptRuns), fixTitle, "")
		acceptance.Sees(t, out, code, 1, "fix PR may-journal/app#41 has no test that fails on base commit", "`0001.1` passed")
	})
	t.Run("0001.6.3 a script test that fails on the head fails naming its ID as failed", func(t *testing.T) {
		t.Parallel()
		out, code, _ := judged(t, scriptFixing(t, scriptSums, scriptBroken), fixTitle, "")
		acceptance.Sees(t, out, code, 1, "changes `0001.2` in adder.test.js, which failed on this branch")
	})
	t.Run("0001.6.4 a script test that does not build on the base fails naming its ID as not built", func(t *testing.T) {
		t.Parallel()
		repo := scriptPull(t, runByNode, map[string]string{"adder.js": fixedScript, "double.js": scriptDouble, "double.test.js": scriptDoubles})
		out, code, _ := judged(t, repo, fixTitle, "")
		acceptance.Sees(t, out, code, 1, "`0001.3` did not build or run")
	})
}

// swiftPull is a Swift app whose PR fixes add and adds its XCTest test. Its
// test command marks the repo when it runs.
func swiftPull(t *testing.T) string {
	t.Helper()
	source := func(op string) string {
		return "/// Returns the sum of a and b.\nfunc add(_ a: Int, _ b: Int) -> Int {\n    a " + op + " b\n}\n"
	}
	repo := acceptance.Example(t, "happyRepo", map[string]string{
		".fitnessrc.json":           `{"requirements":{"testCommand":"touch ran"}}` + "\n",
		"Sources/Adder/Adder.swift": source("-"),
	})
	acceptance.Git(t, repo, "update-ref", "refs/remotes/origin/main", "HEAD")
	acceptance.Commit(t, repo, map[string]string{
		"Sources/Adder/Adder.swift":         source("+"),
		"Tests/AdderTests/AdderTests.swift": "import XCTest\n@testable import Adder\n\nfinal class AdderTests: XCTestCase {\n    func test0001_1() {\n        XCTAssertEqual(add(2, 3), 5)\n    }\n}\n",
	}, "fix(adder): add instead of subtract")
	return repo
}

func Test0001_7(t *testing.T) {
	t.Parallel()
	t.Run("0001.7 a Swift app fix on GitHub's machines reports info naming where it is judged", func(t *testing.T) {
		t.Parallel()
		repo := swiftPull(t)
		pr, _ := json.Marshal(map[string]string{"title": fixTitle, "body": "", "base": "main"})
		rp := acceptance.StandIn(t, map[string][]acceptance.Response{"gh": {
			{Match: []string{"repos/may-journal/app/pulls/41"}, Stdout: string(pr) + "\n"},
		}})
		out, code := acceptance.Fitness(t, repo, append(rp.Env, "GITHUB_ACTIONS=true"), "fix-has-failing-test", "--pr", "may-journal/app#41")
		acceptance.Sees(t, out, code, 0, "fix PR may-journal/app#41 changes Swift app tests `0001.1` in Tests/AdderTests/AdderTests.swift",
			"(here GitHub Actions cannot run the app); the pre-push hook or a self-hosted fitness runner judges the fix")
		if _, err := os.Stat(filepath.Join(repo, "ran")); err == nil {
			t.Errorf("the check ran the Swift test command where requirement tests do not run\n%s", out)
		}
	})
}
