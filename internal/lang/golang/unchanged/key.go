// cspell:ignore SHLVL WINDOWID GOFIPS GOPRIVATE CPPFLAGS CXXFLAGS

package unchanged

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/may-journal/fitness-runner/go/pkg/lang/golang/toolchain"
	"github.com/may-journal/fitness-runner/go/pkg/par"
)

// format numbers the key's layout; a change to what the key covers raises it.
const format = "1"

// input is one run of a check: what it judges and how.
type input struct {
	check string
	// root is the repo, and mods its module folders.
	root string
	mods []string
	// bin is the go tool the check starts.
	bin  string
	args []string
	// skip is the runner's cache folder, which a pass writes and no key reads.
	skip string
}

// key names everything a run reads: this program, its arguments, the
// environment, go's settings in each module and every file in the repo. It
// is false when something is unreadable or lies outside the repo.
func (in input) key() (string, bool) {
	root, err := filepath.Abs(in.root)
	if err != nil {
		return "", false
	}
	parts, err := par.MapErr(context.Background(), 3, 3, func(_ context.Context, i int) (string, error) {
		return in.part(root, i)
	})
	if err != nil {
		return "", false
	}
	h := sha256.New()
	write(h, format, in.check, root, in.bin)
	write(h, in.args...)
	write(h, in.mods...)
	write(h, environment()...)
	write(h, parts...)
	return hex.EncodeToString(h.Sum(nil)), true
}

// part is one of the three parts of the key that read the disk or start go,
// which key reads side by side.
func (in input) part(root string, i int) (string, error) {
	switch i {
	case 0:
		return program()
	case 1:
		return in.settings(root)
	default:
		return tree(root, in.skip)
	}
}

// write adds fields to h, each with its length, then their count, so no two
// lists of fields hash alike.
func write(h hash.Hash, fields ...string) {
	for _, f := range fields {
		fmt.Fprintf(h, "%d:%s,", len(f), f)
	}
	fmt.Fprintf(h, "%d;", len(fields))
}

// program names this check's own executable by path, size and write time,
// which stand for its version and every package built into it.
func program() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	info, err := os.Stat(exe)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s:%d@%d", exe, info.Size(), info.ModTime().UnixNano()), nil
}

// fileHash is the hex SHA-256 of the file at path.
func fileHash(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// volatile lists the variables a shell or terminal changes from one command
// to the next.
var volatile = []string{"PWD", "OLDPWD", "SHLVL", "_", "COLUMNS", "LINES", "TMUX", "WINDOWID"}

// volatileEnds are the endings of variables that name one terminal, session
// or commit, which differ between two runs of the same code.
var volatileEnds = []string{"_PID", "_SESSION_ID", "SESSIONID", "_WINDOW_ID", "_SOCK", "_SOCKET", "_PANE", "_TTY", "_DATE"}

// environment is the sorted environment go and the tests start in, without
// the variables that only name a shell or session. A test may read any
// other variable, so each one is in the key.
func environment() []string {
	var kept []string
	for _, kv := range toolchain.CleanEnv(os.Environ()) {
		if name, _, _ := strings.Cut(kv, "="); !passing(name) {
			kept = append(kept, kv)
		}
	}
	slices.Sort(kept)
	return kept
}

// passing reports whether the variable name is one of volatile or ends in
// one of volatileEnds.
func passing(name string) bool {
	return slices.Contains(volatile, name) ||
		slices.ContainsFunc(volatileEnds, func(end string) bool { return strings.HasSuffix(name, end) })
}

// goSettings are the go env values a run depends on, the three that inside
// and optionalHash read first. GOVERSION is the toolchain the module selects.
var goSettings = []string{
	"GOFLAGS", "GOWORK", "GOENV", "GOVERSION", "GOROOT", "GOOS", "GOARCH", "CGO_ENABLED", "GOEXPERIMENT",
	"GOTOOLCHAIN", "GOMODCACHE", "GOPATH", "GODEBUG", "GOFIPS140", "GOARM64", "GOAMD64",
	"GOPROXY", "GOPRIVATE", "GONOPROXY", "GONOSUMDB", "GOINSECURE", "GOVCS", "GOSUMDB",
	"CC", "CXX", "CGO_CFLAGS", "CGO_CPPFLAGS", "CGO_CXXFLAGS", "CGO_LDFLAGS",
}

// settings is what go answers about its settings in each module, and an
// error when a module reads a file outside root.
func (in input) settings(root string) (string, error) {
	answers, err := par.MapErr(context.Background(), len(in.mods), par.Processes(), func(_ context.Context, i int) (string, error) {
		return in.moduleSettings(root, filepath.Join(root, filepath.FromSlash(in.mods[i])))
	})
	return strings.Join(answers, "\x00"), err
}

// moduleSettings is `go env` in the module at dir with the hash of go's own
// settings file. It is an error when the module reads outside root.
func (in input) moduleSettings(root, dir string) (string, error) {
	out, err := in.ask(dir, append([]string{"env"}, goSettings...)...)
	if err != nil {
		return "", err
	}
	// go env prints one value on each line, in the order asked.
	values := strings.Split(out, "\n")
	if len(values) < len(goSettings) {
		return "", fmt.Errorf("go env printed %d values, want %d", len(values), len(goSettings))
	}
	if err := in.inside(root, dir, values[0], values[1]); err != nil {
		return "", err
	}
	file, err := optionalHash(values[2])
	return out + file, err
}

// optionalHash is the hash of the file at path, or a mark when path is empty
// or names no file.
func optionalHash(path string) (string, error) {
	if path == "" || path == "off" {
		return "none", nil
	}
	sum, err := fileHash(path)
	if os.IsNotExist(err) {
		return "absent", nil
	}
	return sum, err
}
