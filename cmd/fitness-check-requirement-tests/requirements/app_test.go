package requirements

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

// The app's files that the tests change.
const (
	config    = ".fitnessrc.json"
	dayView   = "App/DayView.swift"
	clock     = "App/Clock.swift"
	loose     = "App/Loose.swift"
	mark      = "App/Mark.swift"
	pen       = "App/Pen.swift"
	coverage  = "docs/requirements/coverage.json"
	manyTests = "Tests/Both/0009ManyTests.swift"
	dayTests  = "Tests/Both/0001DayTests.swift"
	macTests  = "Tests/Mac/MacTests.swift"
	dayTest   = "Requirements/DayTests/test0001_1()"
	nameTest  = "Requirements/DayTests/test0001_2(_:in:)"
	phoneTest = "Requirements/DayTests/test0001_3()"
	macTest   = "Requirements/MacTests/test0001_1()"
)

// folders is the app's requirements.testFolders. Each command writes the tests
// it gets to a file of its own in the git folder.
const folders = `[
  {"command": "echo $TESTS > .git/phone", "folders": ["Tests/Both"], "platform": "iOS"},
  {"command": "echo $TESTS > .git/mac", "folders": ["Tests/Both", "Tests/Mac/"], "platform": "macOS"}
]`

// configured is the app's config with these test folders.
func configured(folders string) string {
	return `{"policy": "external", "checks": ["requirement-tests"], "requirements": {"testCommand": "touch .git/suite", "testFolders": ` + folders + `}}` + "\n"
}

// swiftApp is a Swift app with two BookPages and two previews. Both platforms
// run two of its tests, and each platform runs one more alone.
func swiftApp() map[string]string {
	return map[string]string{
		config:                configured(folders),
		dayView:               "struct DayView: View {\n  let clock = Clock()\n}\n",
		clock:                 "struct Clock {}\n",
		loose:                 "struct Loose {}\n",
		"App/NameField.swift": "struct NameField: View {}\n",
		// The namespace is on every page, so a file that adds a group to it
		// is not on them all. One that adds a member is.
		"App/Words.swift":       "enum Words {}\n",
		"App/Words+Verb.swift":  "extension Words {\n  enum Verb {}\n}\n",
		"App/Words+Greet.swift": "extension Words {\n  static func greet() {}\n}\n",
		"App/Samples.swift":     "#if DEBUG\n  struct Samples {\n    let day = DayView()\n  }\n#endif\n",
		"App/Storybook/Pages.swift": "import StorybookKit\n\nextension Pages {\n  static let all = [\n" +
			"    BookPage(title: \"0001.1 A day\") { DayCard() },\n    BookPage(title: \"0001.2 A name\") { NameCard() },\n  ]\n}\n",
		"App/Storybook/Cards.swift": "struct DayCard: View {\n  let day = DayView()\n  let words = Words.greet()\n}\n\n" +
			"struct NameCard: View {\n  let name = NameField()\n  let words = Words.greet()\n}\n",
		mark:                    "struct Mark: View {}\n",
		pen:                     "struct Pen {}\n",
		"App/SampleMarks.swift": "#if DEBUG\n  enum SampleMarks {\n    static func many() -> [Pen] { [] }\n  }\n#endif\n",
		"App/MarkPreviews.swift": "#if DEBUG\n  private typealias Sample = SampleMarks\n\n" +
			"  #Preview(\"0001.2.1 A mark\") {\n    Mark()\n  }\n\n" +
			"  #Preview(\"0001.3 A mark beside many\") {\n    Mark(beside: Sample.many())\n  }\n#endif\n",
		dayTests: "extension Requirements {\n  @Suite struct DayTests {\n    @Test func test0001_1() {}\n\n" +
			"    // func test0001_9() is a comment.\n" +
			"    @Test func test0001_2(_ name: Pair<Int, Int>, in day: (Int) -> Int) {}\n  }\n}\n\n" +
			"#if os(iOS)\n  extension Requirements.DayTests {\n    @Test func test0001_3() {}\n  }\n#endif\n",
		macTests: "typealias MacSuite = Requirements.MacTests\n\nextension Requirements {\n  @Suite struct MacTests {}\n}\n\n" +
			"extension MacSuite {\n  @Test func test0001_1() {}\n}\n",
	}
}

// appRepo is a commit of swiftApp with files over it, whose commit hook is
// fitness.
func appRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	repo := acceptance.Example(t, "happyRepo", acceptance.With(swiftApp(), files))
	hook := "#!/bin/sh\nexec '" + acceptance.Installer(t) + "' -- hook pre-commit\n"
	acceptance.Write(t, repo, map[string]string{".git/hooks/pre-commit": hook})
	return repo
}

// mappedRepo is appRepo with one command and a coverage map that git ignores.
// It has n tests more, in a file of their own.
func mappedRepo(t *testing.T, n int, covered string) string {
	t.Helper()
	tests := "struct ManyTests {\n"
	for i := range n {
		tests += fmt.Sprintf("  @Test func test0009_%d() {}\n", i+1)
	}
	repo := appRepo(t, map[string]string{
		config:       configured(`[{"command": "echo $TESTS > .git/all", "folders": ["Tests/Both"]}]`),
		".gitignore": coverage + "\n",
		manyTests:    tests + "}\n",
	})
	acceptance.Write(t, repo, map[string]string{coverage: covered})
	return repo
}

// rows is a coverage map in which the first n tests of mappedRepo's file ran
// file. Test 1 ran the fewest others.
func rows(n int, file string) string {
	var out []string
	for i := range n {
		out = append(out, fmt.Sprintf(`"0009.%d": ["%s"%s]`, i+1, file, strings.Repeat(`, "App/Other.swift"`, i)))
	}
	return "{" + strings.Join(out, ", ") + "}"
}

// many names the first n tests of mappedRepo's file, in the order a command
// gets them.
func many(n int) []string {
	var names []string
	for i := range n {
		names = append(names, fmt.Sprintf("ManyTests/test0009_%d()", i+1))
	}
	slices.Sort(names)
	return names
}

// commit changes each file of repo that is named and commits it, returning
// what the hook printed and git's exit code.
func commit(t *testing.T, repo string, files ...string) (string, int) {
	t.Helper()
	change(t, repo, files...)
	acceptance.Git(t, repo, "add", "-A")
	return acceptance.User(t, repo, nil, "commit", "-m", "feat(day): change it")
}

// change adds a line to each file, or starts it.
func change(t *testing.T, repo string, files ...string) {
	t.Helper()
	for _, file := range files {
		body, _ := os.ReadFile(filepath.Join(repo, file))
		acceptance.Write(t, repo, map[string]string{file: string(body) + "\n"})
	}
}

// ran asserts which tests the command that writes to name got; none for a
// command that did not run.
func ran(t *testing.T, repo, name string, tests ...string) {
	t.Helper()
	path := filepath.Join(repo, ".git", name)
	body, err := os.ReadFile(path)
	if got, want := strings.TrimSpace(string(body)), strings.Join(tests, " "); got != want || (err == nil) != (len(tests) > 0) {
		t.Errorf("the %s command got the tests %q, want %q", name, got, want)
	}
	_ = os.Remove(path)
}

// noSuite asserts that the command for the whole suite did not run.
func noSuite(t *testing.T, repo string) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(repo, ".git", "suite")); err == nil {
		t.Error("the whole suite ran")
	}
}
