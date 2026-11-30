// Package git reads git for the checks that judge a commit or the
// index. A git that cannot answer is an internal error, which reports as
// info, never as a finding and never as a silent pass.
package git

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

// Output runs git in root and returns its stdout. A git that cannot start,
// is stopped by a signal or exits nonzero is an internal error naming git's
// last line of output.
func Output(root string, args ...string) (string, error) {
	o := run(root, args)
	if err := failure(o, args); err != nil {
		return "", err
	}
	return o.Stdout, nil
}

// Exits runs git in root and returns its exit code, 0 or 1 as a yes-or-no
// command such as check-ignore answers. Any other end is an internal error.
func Exits(root string, args ...string) (int, error) {
	o := run(root, args)
	if err := o.EnvErr("git " + args[0]); err != nil {
		return 0, err
	}
	if o.Code > 1 {
		return 0, failure(o, args)
	}
	return o.Code, nil
}

// Lines runs git in root and returns the trimmed, non-empty lines of its
// stdout, or the error Output gives.
func Lines(root string, args ...string) ([]string, error) {
	out, err := Output(root, args...)
	if err != nil {
		return nil, err
	}
	var lines []string
	for _, line := range strings.Split(out, "\n") {
		if trimmed := strings.TrimSpace(line); trimmed != "" {
			lines = append(lines, trimmed)
		}
	}
	return lines, nil
}

func run(root string, args []string) checkkit.Outcome {
	cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	return checkkit.Exec(cmd)
}

// failure is the internal error for a git run that did not exit 0, or nil.
func failure(o checkkit.Outcome, args []string) error {
	if err := o.EnvErr("git " + args[0]); err != nil {
		return err
	}
	if o.Err == nil {
		return nil
	}
	return checkkit.NoVerdict("git "+args[0], o.Code, o.Stderr)
}

// Messages returns the messages of root's n newest commits, newest first.
// A repo with no commit yet has none.
func Messages(root string, n int) ([]string, error) {
	if born, err := HasCommits(root); err != nil || !born {
		return nil, err
	}
	out, err := Output(root, "log", "-n", fmt.Sprint(n), "-z", "--format=%B")
	if err != nil {
		return nil, err
	}
	if out == "" {
		return nil, nil
	}
	return strings.Split(strings.TrimSuffix(out, "\x00"), "\x00"), nil
}

// HasCommits reports whether HEAD names a commit; a repo with none yet
// reads false. A folder that is no repo is an internal error.
func HasCommits(root string) (bool, error) {
	code, err := Exits(root, "rev-parse", "--verify", "-q", "HEAD")
	return code == 0, err
}

// OwnCommits returns the newest-first commits from tip that no origin branch
// other than origin/<branch> holds, or those not on the default base when
// that base is unknown. A git that cannot answer is an internal error.
func OwnCommits(root, tip, branch, base string) ([]string, error) {
	known, err := Exits(root, "rev-parse", "-q", "--verify", base)
	if err != nil {
		return nil, err
	}
	branch = strings.TrimPrefix(branch, "refs/heads/")
	if branch == "" || known != 0 {
		return Lines(root, "rev-list", tip, "--not", base)
	}
	return Lines(root, "rev-list", tip, "--not", "--exclude=origin/"+branch, "--remotes=origin")
}
