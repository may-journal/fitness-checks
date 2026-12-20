package requirement

import (
	"os"
	"os/exec"
	"strings"

	"github.com/may-journal/fitness-checks/internal/config"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

// TestCommandKey is the .fitnessrc.json key naming the shell command that
// runs the repo's requirement tests. The requirements check lists it in its
// --describe.
const TestCommandKey = "requirements.testCommand"

// commandConfig is the requirements key of .fitnessrc.json that names the
// test command.
type commandConfig struct {
	Requirements struct {
		TestCommand string `json:"testCommand"`
	} `json:"requirements"`
}

// TestCommand resolves requirements.testCommand, empty when the repo names none.
func TestCommand(root string) (string, error) {
	var c commandConfig
	if err := config.Read(root, &c); err != nil {
		return "", err
	}
	return strings.TrimSpace(c.Requirements.TestCommand), nil
}

// RunTests runs command with sh from dir and returns its combined output and
// exit code. A shell that cannot start or is stopped by a signal is an error.
func RunTests(dir, command string) (checkkit.Outcome, error) {
	cmd := exec.Command("sh", "-c", command)
	cmd.Dir = dir
	out := checkkit.ExecCombined(cmd)
	return out, out.EnvErr(command)
}

// TestsSkipped says why the requirement tests may not run here, or "" when
// they may. Actions has no machine that can run the app, and the commit hook
// would wait on the suite for every commit.
func TestsSkipped() string {
	switch {
	case os.Getenv("GITHUB_ACTIONS") == "true":
		return "GitHub Actions cannot run the app"
	case os.Getenv("FITNESS_INTERNAL_HOOK") == "pre-commit":
		return "the commit hook leaves the suite to a push"
	}
	return ""
}
