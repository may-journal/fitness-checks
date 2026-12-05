package acceptance

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// BrokenTool returns a PATH whose name runs the shell script ahead of the real
// tools, so one tool misbehaves like a broken install.
func BrokenTool(t *testing.T, name, script string) string {
	t.Helper()
	dir := t.TempDir()
	Write(t, dir, map[string]string{name: "#!/bin/sh\n" + script})
	return "PATH=" + dir + string(os.PathListSeparator) + os.Getenv("PATH")
}

// CrashingGo returns a PATH whose go prints message and exits 2 when its first
// argument is sub, else runs the real go.
func CrashingGo(t *testing.T, sub, message string) string {
	t.Helper()
	real, err := exec.LookPath("go")
	MustDo(t, err)
	return BrokenTool(t, "go", "[ \"$1\" = "+sub+" ] && { echo '"+message+"' >&2; exit 2; }\nexec \""+real+"\" \"$@\"\n")
}

// KilledGo returns a PATH whose go kills itself when its first argument is
// sub, as an out-of-memory kill would. Otherwise it runs the real go.
func KilledGo(t *testing.T, sub string) string {
	t.Helper()
	real, err := exec.LookPath("go")
	MustDo(t, err)
	return BrokenTool(t, "go", "[ \"$1\" = "+sub+" ] && kill -9 $$\nexec \""+real+"\" \"$@\"\n")
}

// Rerun is a user's repo that one Go check judges run after run at a
// terminal, with a go that logs its calls.
type Rerun struct {
	// Repo is the repo's folder.
	Repo string
	// Settings is the file go reads its own settings from, as `go env -w`
	// writes it.
	Settings string
	check    string
	env      []string
	tool     string
	calls    string
}

// NewRerun commits files over happyRepo for check to judge, with env added
// to each run. No run is a CI run unless env sets CI.
func NewRerun(t *testing.T, check string, files map[string]string, env ...string) *Rerun {
	t.Helper()
	repo := Example(t, "happyRepo", files)
	real, err := exec.LookPath("go")
	MustDo(t, err)
	r := &Rerun{Repo: repo, Settings: filepath.Join(t.TempDir(), "env"), check: check, tool: t.TempDir(), calls: filepath.Join(t.TempDir(), "go.log")}
	// The go on PATH logs its arguments, runs what During left for its
	// first one, then runs the real go.
	script := "echo \"$*\" >> \"" + r.calls + "\"\n[ -f \"" + r.tool + "/during-$1\" ] && . \"" + r.tool + "/during-$1\"\nexec \"" + real + "\" \"$@\"\n"
	path := BrokenTool(t, "go", script)
	r.env = append([]string{path, "CI=", "GOENV=" + r.Settings}, env...)
	return r
}

// During makes each later `go <sub>` run the shell script first, in the
// folder go runs in; an empty script runs nothing.
func (r *Rerun) During(t *testing.T, sub, script string) {
	t.Helper()
	Write(t, r.tool, map[string]string{"during-" + sub: script})
}

// Fitness runs `fitness-install -- <check>` in the repo with env added, and
// returns what it printed and its exit code.
func (r *Rerun) Fitness(t *testing.T, env ...string) (string, int) {
	t.Helper()
	return Fitness(t, r.Repo, append(slices.Clone(r.env), env...), r.check)
}

// Calls returns the arguments of every go call so far, one call a line.
func (r *Rerun) Calls() string {
	raw, _ := os.ReadFile(r.calls)
	return string(raw)
}

// Judged counts how often go has run sub, such as test or vet, over the
// repo's packages.
func (r *Rerun) Judged(sub string) int {
	return Occurrences(r.calls, sub+" ./...\n")
}

// CrashingGit returns a PATH whose git exits 128 printing message when its
// arguments, after any -C directory, start with args. Any other call runs the
// real git.
func CrashingGit(t *testing.T, args, message string) string {
	t.Helper()
	real, err := exec.LookPath("git")
	MustDo(t, err)
	script := "[ \"$1\" = -C ] && shift 2\n" +
		"case \"$*\" in\n" + shellQuote(args) + "*) echo " + shellQuote(message) + " >&2; exit 128;;\nesac\n" +
		"exec \"" + real + "\" \"$@\"\n"
	return BrokenTool(t, "git", script)
}

// shellQuote wraps s in single quotes for a shell script.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
