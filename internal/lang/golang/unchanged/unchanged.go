// Package unchanged lets a Go check pass a repo it already passed without
// starting the go tool, when nothing go reads has changed. It trusts only an
// exact match of its key, so any doubt runs the check again.
package unchanged

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

// folder holds the remembered passes, under the runner's cache folder.
const folder = "passed-runs"

// unusedFor is how long a remembered pass goes unused before a later pass
// deletes it, the time the runner keeps an unused release.
const unusedFor = 30 * 24 * time.Hour

// Run passes mods when judge last passed the same repo, and otherwise gives
// judge's answer, remembering a pass. A CI run always judges.
func Run(check, root, bin string, args, mods []string, judge func() (checkkit.Result, error)) (checkkit.Result, error) {
	past, ok := recall(input{check: check, root: root, bin: bin, args: args, mods: mods})
	if !ok {
		return judge()
	}
	if past.passed() {
		return checkkit.Pass(len(mods)), nil
	}
	res, err := judge()
	if err == nil && clean(res) {
		past.remember()
	}
	return res, err
}

// clean reports whether res is a pass that says nothing else.
func clean(res checkkit.Result) bool {
	return res.Ok && len(res.Errors) == 0 && len(res.Info) == 0 && len(res.Findings) == 0
}

// memory is where one run's pass is remembered: a file named by its key.
type memory struct {
	in   input
	key  string
	path string
}

// recall finds the memory of in, and is false in CI, with no cache folder,
// or when in has no key.
func recall(in input) (memory, bool) {
	cache, ok := store()
	if !ok {
		return memory{}, false
	}
	// A cache folder inside the repo changes with each pass, so no key reads it.
	in.skip = cache
	key, ok := in.key()
	return memory{in: in, key: key, path: filepath.Join(cache, folder, in.check, key)}, ok
}

// store is the runner's cache folder, and false in CI or when none is known.
func store() (string, bool) {
	if os.Getenv("CI") != "" {
		return "", false
	}
	cache, err := cacheDir()
	return cache, err == nil
}

// cacheDir is the runner's cache folder: FITNESS_CACHE_DIR when set, else
// fitness under XDG_CACHE_HOME, else ~/.cache/fitness.
func cacheDir() (string, error) {
	if path := os.Getenv("FITNESS_CACHE_DIR"); path != "" {
		return filepath.Abs(path)
	}
	if path := os.Getenv("XDG_CACHE_HOME"); path != "" {
		return filepath.Abs(filepath.Join(path, "fitness"))
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".cache", "fitness"), nil
}

// passed reports whether the run passed before, and marks its memory used.
func (m memory) passed() bool {
	info, err := os.Stat(m.path)
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	now := time.Now()
	_ = os.Chtimes(m.path, now, now)
	return true
}

// remember records the pass and deletes the passes unused for 30 days. It
// records nothing when a file changed while go ran, since go then judged a
// repo no key names.
func (m memory) remember() {
	if after, still := m.in.key(); !still || after != m.key {
		return
	}
	dir := filepath.Dir(m.path)
	if os.MkdirAll(dir, 0o755) != nil {
		return
	}
	note, _ := json.Marshal(map[string]any{"check": m.in.check, "root": m.in.root, "modules": m.in.mods})
	save(m.path, append(note, '\n'))
	forget(dir, time.Now().Add(-unusedFor))
}

// save writes data at path in one step, so no run reads half a file. A
// cache it cannot write only costs the next run its time.
func save(path string, data []byte) {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".writing-*")
	if err != nil {
		return
	}
	_, err = tmp.Write(data)
	if errors.Join(err, tmp.Close()) == nil && os.Rename(tmp.Name(), path) == nil {
		return
	}
	_ = os.Remove(tmp.Name())
}

// forget deletes each file in dir last used before cutoff.
func forget(dir string, cutoff time.Time) {
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if info, err := e.Info(); err == nil && info.ModTime().Before(cutoff) {
			_ = os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}
