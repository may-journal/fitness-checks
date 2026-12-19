package main

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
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

// execute runs b within limit. Its error is errOverLimit when the cap
// stopped it, or the internal error of a build that could not run.
func execute(root string, b build, limit time.Duration) (checkkit.Outcome, error) {
	ctx, cancel := limitContext(limit)
	defer cancel()
	cmd := b.cmd(ctx, root)
	if limit > 0 {
		cmd = limited(cmd)
	}
	out := checkkit.ExecCombined(cmd)
	if ctx.Err() != nil {
		return out, errOverLimit
	}
	return out, out.EnvErr(b.command())
}

// limited starts cmd in its own process group under ctx, so the cap stops
// the build and every process it started.
func limited(cmd *exec.Cmd) *exec.Cmd {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = time.Second
	return cmd
}

// limitContext is the context a build runs under: done at limit, or never
// when limit is 0.
func limitContext(limit time.Duration) (context.Context, context.CancelFunc) {
	if limit <= 0 {
		return context.WithCancel(context.Background())
	}
	return context.WithTimeout(context.Background(), limit)
}

// overLimitNote says a build ran past the cap and the push hook builds it.
func overLimitNote(b build, limit time.Duration) string {
	return fmt.Sprintf("%s took over %d seconds, so the commit hook stopped it; the push hook builds it: %s",
		b.label, int(limit.Seconds()), b.command())
}
