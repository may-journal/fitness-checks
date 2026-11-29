// Package git reads git for the checks that judge a commit or the
// index. A git that cannot answer is an internal error, which reports as
// info, never as a finding and never as a silent pass.
package git

import (
	"fmt"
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
func Messages(root string, n int) ([]string, error) {
	out, err := Output(root, "log", "-n", fmt.Sprint(n), "-z", "--format=%B")
	if err != nil {
		return nil, err
	}
	if out == "" {
		return nil, nil
	}
	return strings.Split(strings.TrimSuffix(out, "\x00"), "\x00"), nil
}
