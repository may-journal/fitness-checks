package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"

	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

// errOverLimit is a commit hook build stopped at the cap.
var errOverLimit = errors.New("the build ran past the commit hook's cap")

// commitLimit is the cap on each commit hook build. Other runs get 0, for
// none beyond the engine's stage limit.
func commitLimit(c compileConfig, commit bool) time.Duration {
	if !commit {
		return 0
	}
	seconds := c.CommitSeconds
	if seconds <= 0 {
		seconds = defaultCommitSeconds
	}
	return time.Duration(seconds) * time.Second
}

// deadline is when a build started now must end under limit, or the zero
// time for none. A retry shares its build's deadline.
func deadline(limit time.Duration) time.Time {
	if limit <= 0 {
		return time.Time{}
	}
	return time.Now().Add(limit)
}

// execute runs b by end, when it is set. Its error is errOverLimit when the
// cap stopped it, or the internal error of a build that could not run.
func execute(root string, b build, end time.Time) (checkkit.Outcome, error) {
	if end.IsZero() {
		out := checkkit.ExecCombined(b.cmd(context.Background(), root))
		return out, out.EnvErr(b.command())
	}
	capped, cancel := context.WithDeadline(context.Background(), end)
	defer cancel()
	// Its own process group keeps the build from the terminal's Ctrl-C, so
	// the signal cancels it here instead.
	ctx, stop := signal.NotifyContext(capped, os.Interrupt, syscall.SIGTERM)
	defer stop()
	out := checkkit.ExecCombined(limited(b.cmd(ctx, root)))
	if errors.Is(capped.Err(), context.DeadlineExceeded) {
		return out, errOverLimit
	}
	return out, out.EnvErr(b.command())
}

// limited starts cmd in its own process group, so cancelling its context
// stops the build and every process it started.
func limited(cmd *exec.Cmd) *exec.Cmd {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = time.Second
	return cmd
}

// overLimitNote says a build ran past the cap and the push hook builds it.
func overLimitNote(b build, limit time.Duration) string {
	return fmt.Sprintf("%s took over %d seconds, so the commit hook stopped it; the push hook builds it: %s",
		b.label, int(limit.Seconds()), b.command())
}
