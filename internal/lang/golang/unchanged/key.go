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
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/may-journal/fitness-runner/go/pkg/lang/golang/toolchain"
	"github.com/may-journal/fitness-runner/go/pkg/par"
)

// format numbers the key's layout; a change to what the key covers raises it.
const format = "3"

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
	// keys finds the files the check reads, and nil means every file.
	keys *regexp.Regexp
}

// snapshot is one reading of all a run depends on.
type snapshot struct {
	// key names it, program stamps the check and settings are go's answers.
	key, program, settings string
	files                  files
	// ignored are the embedded and ignored files the build may read, and
	// settled is false when one was written at or after since.
	ignored []string
	settled bool
}

// key reads all a run depends on, with the embedded and ignored files the
// build may read.
// It takes the program and settings from prior when given, and is false for
// a file it cannot read.
func (in input) key(e embeds, since time.Time, prior *snapshot) (snapshot, bool) {
	root, err := filepath.Abs(in.root)
	if err != nil {
		return snapshot{}, false
	}
	var s snapshot
	parts, err := par.MapErr(context.Background(), 3, 3, func(_ context.Context, i int) (string, error) {
		switch {
		case i < 2 && prior != nil:
			return []string{prior.program, prior.settings}[i], nil
		case i < 2:
			return in.part(root, i)
		}
		got, err := tree(root, in.skip, in.keys)
		if err != nil {
			return "", err
		}
		sum, ignored, err := e.hash(root, got)
		s.files, s.ignored, s.settled = got, ignored, writtenBefore(root, ignored, since)
		return got.sum + sum, err
	})
	if err != nil {
		return snapshot{}, false
	}
	h := sha256.New()
	write(h, format, in.check, root, in.bin)
	write(h, in.args...)
	write(h, in.mods...)
	write(h, environment()...)
	write(h, parts...)
	s.key, s.program, s.settings = hex.EncodeToString(h.Sum(nil)), parts[0], parts[1]
	return s, true
}

// part is the program's stamp or go's settings, which key reads side by
// side with the files.
func (in input) part(root string, i int) (string, error) {
	if i == 0 {
		return program()
	}
	return in.settings(root)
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
