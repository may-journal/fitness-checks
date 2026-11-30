package acceptance

import (
	"os"
	"os/exec"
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
