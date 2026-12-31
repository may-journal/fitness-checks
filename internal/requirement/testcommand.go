package requirement

import (
	"os"
	"os/exec"
	"slices"
	"strings"

	"github.com/may-journal/fitness-checks/internal/config"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

// TestCommandKey is the .fitnessrc.json key naming the shell command that
// runs the repo's requirement tests. The requirements check lists it in its
// --describe.
const TestCommandKey = "requirements.testCommand"

// TestFoldersKey is the .fitnessrc.json key naming the repo's Swift test
// folders. The requirements check lists it in its --describe too.
const TestFoldersKey = "requirements.testFolders"

// commandConfig is the requirements key of .fitnessrc.json that says how the
// tests run.
type commandConfig struct {
	Requirements struct {
		TestCommand string        `json:"testCommand"`
		TestFolders []TestFolders `json:"testFolders"`
	} `json:"requirements"`
}

// TestFolders is one command and the test folders whose tests it can run.
type TestFolders struct {
	// Command is the shell command that runs the tests named in $TESTS.
	Command string `json:"command"`
	// Folders are the test folders, from the repo root.
	Folders []string `json:"folders"`
	// Platform is the os() name the command builds for, such as iOS. The
	// command runs no test that the code leaves out there.
	Platform string `json:"platform"`
}

// TestCommand resolves requirements.testCommand, empty when the repo names none.
func TestCommand(root string) (string, error) {
	c, err := readCommands(root)
	return strings.TrimSpace(c.Requirements.TestCommand), err
}

// ReadTestFolders resolves requirements.testFolders, empty when the repo
// names none.
func ReadTestFolders(root string) ([]TestFolders, error) {
	c, err := readCommands(root)
	return c.Requirements.TestFolders, err
}

func readCommands(root string) (commandConfig, error) {
	var c commandConfig
	err := config.Read(root, &c)
	return c, err
}

// RunTests runs command with sh from dir and returns its combined output and
// exit code. A shell that cannot start or is stopped by a signal is an error.
func RunTests(dir, command string) (checkkit.Outcome, error) {
	return runShell(dir, command, os.Environ())
}

// RunNamedTests runs command as RunTests does, with the tests to run in
// $TESTS, a space between them.
func RunNamedTests(dir, command string, tests []string) (checkkit.Outcome, error) {
	env := slices.DeleteFunc(os.Environ(), hookGit)
	return runShell(dir, command, append(env, "TESTS="+strings.Join(tests, " ")))
}

func runShell(dir, command string, env []string) (checkkit.Outcome, error) {
	cmd := exec.Command("sh", "-c", command)
	cmd.Dir, cmd.Env = dir, env
	out := checkkit.ExecCombined(cmd)
	return out, out.EnvErr(command)
}

// hookGit reports a variable by which git tells a hook where the committing
// repo is. A build that reads another repo, such as a Swift package, would
// look in the wrong one.
func hookGit(entry string) bool {
	name, _, _ := strings.Cut(entry, "=")
	return slices.Contains([]string{"GIT_DIR", "GIT_COMMON_DIR", "GIT_INDEX_FILE", "GIT_PREFIX", "GIT_WORK_TREE"}, name)
}

// TestsSkipped says why the whole requirement suite may not run here, or ""
// when it may. Actions has no machine that can run the app, and the commit
// hook would wait on the suite for every commit.
func TestsSkipped() string {
	switch {
	case InActions():
		return "GitHub Actions cannot run the app"
	case Committing():
		return "the commit hook leaves the suite to a push"
	}
	return ""
}

// InActions reports a run in GitHub Actions.
func InActions() bool {
	return os.Getenv("GITHUB_ACTIONS") == "true"
}

// Committing reports a run in the commit hook.
func Committing() bool {
	return os.Getenv("FITNESS_INTERNAL_HOOK") == "pre-commit"
}
