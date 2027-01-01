package requirements

import (
	"os"
	"path/filepath"
	"strings"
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
		// Xcode marks a result with a character of Apple's own, a terminal with a cross.
		for _, mark := range []string{"\U001008C4", "\u200b\U001008C4", "✘"} {
			repo := commandRepo(t, "cat xcode.txt; exit 65")
			acceptance.Write(t, repo, map[string]string{"xcode.txt": mark + " Test test0001_1(_:) recorded an issue at DayTests.swift:11:7: Expectation failed\n" +
				"Failing tests:\n\t-[DayTests test0001_2(_:)]\n\n** TEST EXECUTE FAILED **\n"})
			out, code = acceptance.Fitness(t, repo, nil, "requirement-tests")
			acceptance.Sees(t, out, code, 1, "✖ Test test0001_1(_:) recorded an issue at DayTests.swift:11:7", "✖ -[DayTests test0001_2(_:)]", "** TEST EXECUTE FAILED **")
		}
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

func Test0001_3(t *testing.T) {
	t.Parallel()
	t.Run("0001.3.1 a commit of a test file gives each command that file's tests", func(t *testing.T) {
		t.Parallel()
		repo := appRepo(t, nil)
		out, code := commit(t, repo, macTests)
		acceptance.Sees(t, out, code, 0, "All 1 checks passed", "tests the changed files need: 1, run by echo $TESTS > .git/mac")
		ran(t, repo, "mac", macTest)
		ran(t, repo, "phone")
		// A file in a new folder under a test folder is one of its tests.
		acceptance.Write(t, repo, map[string]string{"Tests/Both/More/0001OldTests.swift": "final class OldTests: XCTestCase {\n  func test0001_2() {}\n}\n"})
		out, code = commit(t, repo)
		acceptance.Sees(t, out, code, 0)
		ran(t, repo, "phone", "OldTests/test0001_2")
		ran(t, repo, "mac", "OldTests/test0001_2")
		noSuite(t, repo)
	})
	t.Run("0001.3.2 a commit of an app file runs the tests of the pages that draw it", func(t *testing.T) {
		t.Parallel()
		repo := appRepo(t, nil)
		out, code := commit(t, repo, dayView)
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		ran(t, repo, "phone", dayTest)
		ran(t, repo, "mac", dayTest, macTest)
		commit(t, repo, "App/NameField.swift")
		ran(t, repo, "phone", nameTest)
		ran(t, repo, "mac", nameTest)
		commit(t, repo, "App/Words+Greet.swift")
		ran(t, repo, "phone", dayTest, nameTest)
		// Two previews show a mark: one of 0001.2's first WHEN, and one of 0001.3.
		commit(t, repo, mark)
		ran(t, repo, "phone", nameTest, phoneTest)
		ran(t, repo, "mac", nameTest)
		noSuite(t, repo)
	})
	t.Run("0001.3.3 a file no page draws runs the tests of the nearest files that use it", func(t *testing.T) {
		t.Parallel()
		repo := appRepo(t, nil)
		out, code := commit(t, repo, clock)
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		ran(t, repo, "phone", dayTest)
		ran(t, repo, "mac", dayTest, macTest)
		// A preview gets its pens from made-up data behind DEBUG, by a short name.
		commit(t, repo, pen)
		ran(t, repo, "phone", phoneTest)
	})
	t.Run("0001.3.4 a test for one platform runs only there", func(t *testing.T) {
		t.Parallel()
		repo := appRepo(t, nil)
		out, code := commit(t, repo, dayTests)
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		ran(t, repo, "phone", dayTest, nameTest, phoneTest)
		ran(t, repo, "mac", dayTest, nameTest)
		// The other branches of a condition count too, and a flag settles nothing.
		conditions := map[string][2]bool{
			"#if !os(iOS)": {false, true}, "#if os(iOS) || os(visionOS)": {true, false}, "#if os(macOS) && DEBUG": {false, true},
			"#if DEBUG": {true, true}, "#if os(iOS)\n#else": {false, true}, "#if os(iOS)\n#elseif os(macOS)": {false, true},
			"#if os(iOS)\n#endif\n#if DEBUG\n#else": {true, true},
		}
		for condition, runs := range conditions {
			acceptance.Write(t, repo, map[string]string{macTests: "struct MacTests {}\n", dayTests: condition + "\nstruct DayTests {\n  @Test func test0001_1() {}\n}\n#endif\n"})
			commit(t, repo)
			for i, name := range []string{"phone", "mac"} {
				if runs[i] {
					ran(t, repo, name, "DayTests/test0001_1()")
				} else {
					ran(t, repo, name)
				}
			}
		}
	})
	t.Run("0001.3.5 a failed test stops the commit", func(t *testing.T) {
		t.Parallel()
		failing := configured(`[{"command": "echo '--- FAIL: '$TESTS; exit 1", "folders": ["Tests/Both"]}, {"command": "echo $TESTS > .git/mac", "folders": ["Tests/Mac"]}]`)
		repo := appRepo(t, map[string]string{config: failing})
		out, code := commit(t, repo, dayView)
		acceptance.Sees(t, out, code, 1, "--- FAIL: "+dayTest)
		ran(t, repo, "mac")
		if log, _ := acceptance.User(t, repo, nil, "log", "--oneline"); strings.Contains(log, "change it") {
			t.Errorf("the commit went through:\n%s", log)
		}
	})
	t.Run("0001.3.6 a file no test covers runs none and is named", func(t *testing.T) {
		t.Parallel()
		repo := appRepo(t, nil)
		for _, file := range []string{loose, "App/Words+Verb.swift", "App/Samples.swift"} {
			out, code := commit(t, repo, file)
			acceptance.ShowsInfo(t, out, code, "requirement-tests", "no requirement test found for "+file+"; a push runs them all")
		}
		out, code := commit(t, repo, "README.md")
		acceptance.ShowsInfo(t, out, code, "requirement-tests", "no Swift file changed, so no requirement test ran")
		acceptance.Write(t, repo, map[string]string{"App/1.swift": "\n", "App/2.swift": "\n", "App/3.swift": "\n", "App/4.swift": "\n", "App/5.swift": "\n", "App/6.swift": "\n"})
		out, code = commit(t, repo)
		acceptance.ShowsInfo(t, out, code, "requirement-tests", "App/5.swift and 1 more; a push runs them all")
		ran(t, repo, "phone")
		ran(t, repo, "mac")
		noSuite(t, repo)
	})
}

func Test0001_4(t *testing.T) {
	t.Parallel()
	t.Run("0001.4.1 --changed runs the tests of the files that differ from the last commit", func(t *testing.T) {
		t.Parallel()
		repo := appRepo(t, nil)
		change(t, repo, clock)
		out, code := acceptance.Fitness(t, repo, nil, "requirement-tests", "--changed")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		ran(t, repo, "phone", dayTest)
		ran(t, repo, "mac", dayTest, macTest)
		acceptance.Git(t, repo, "checkout", "-q", ".")
		acceptance.Write(t, repo, map[string]string{"Tests/Both/0002NewTests.swift": "struct NewTests {\n  @Test func test0002_1() {}\n}\n"})
		_, _ = acceptance.Fitness(t, repo, nil, "requirement-tests", "--changed")
		ran(t, repo, "phone", "NewTests/test0002_1()")
		ran(t, repo, "mac", "NewTests/test0002_1()")
		noSuite(t, repo)
	})
	t.Run("0001.4.2 --changed without test folders fails naming the key", func(t *testing.T) {
		t.Parallel()
		out, code := acceptance.Fitness(t, commandRepo(t, "true"), nil, "requirement-tests", "--changed")
		acceptance.Sees(t, out, code, 1, "--changed needs requirements.testFolders in .fitnessrc.json")
	})
	t.Run("0001.4.3 an entry that can run no test fails", func(t *testing.T) {
		t.Parallel()
		repo := appRepo(t, map[string]string{config: configured(`[{"command": "echo $TESTS", "folders": ["Tests/Gone"]}, {"command": "make test", "folders": ["Tests/Both"]}]`)})
		out, code := acceptance.Fitness(t, repo, nil, "requirement-tests", "--changed")
		acceptance.Sees(t, out, code, 1, "requirements.testFolders entry 1 names Tests/Gone, which is no folder in this repo",
			"requirements.testFolders entry 2 needs folders and a command that runs the tests in $TESTS")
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
