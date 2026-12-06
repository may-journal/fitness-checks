// Package unchanged lets a Go check pass a repo it already passed without
// starting the go tool, when nothing go reads has changed. It trusts only an
// exact match of its key, so any doubt runs the check again.
package unchanged

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"time"

	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

// folder holds the remembered passes, under the runner's cache folder.
const folder = "passed-runs"

// unusedFor is how long a remembered pass goes unused before a later pass
// deletes it, the time the runner keeps an unused release.
const unusedFor = 30 * 24 * time.Hour

// Run passes mods when judge passed the same files reads finds, any for nil.
// Otherwise, and always in CI, it gives judge's answer, keeping a pass outside CI.
func Run(check, root, bin string, reads *regexp.Regexp, args, mods []string, judge func() (checkkit.Result, error)) (checkkit.Result, error) {
	past, ok := recall(input{check: check, root: root, bin: bin, args: args, mods: mods, keys: reads})
	if !ok {
		return judge()
	}
	if past.passed() {
		return checkkit.Pass(len(mods)), nil
	}
	start := time.Now()
	embedded := past.embedded()
	res, err := judge()
	if err == nil && clean(res) {
		past.remember(embedded, start)
	}
	return res, err
}

// embedded starts go list beside the check when a changed Go file may
// embed more. It returns a wait for the embeds that key the pass, or nil
// embeds for the kept ones.
func (m memory) embedded() func() (*embeds, error) {
	if !m.embeds.stale(m.root, m.now.files, m.now.settings) {
		return func() (*embeds, error) { return nil, nil }
	}
	var e embeds
	listed := make(chan error, 1)
	go func() {
		var err error
		e, err = m.in.listed(m.root)
		listed <- err
	}()
	return func() (*embeds, error) {
		err := <-listed
		return &e, err
	}
}

// clean reports whether res is a pass that says nothing else.
func clean(res checkkit.Result) bool {
	return res.Ok && len(res.Errors) == 0 && len(res.Info) == 0 && len(res.Findings) == 0
}

// memory is where one run's pass is remembered: a file named by its key.
type memory struct {
	in input
	// root is the repo's absolute path, cache the runner's cache folder.
	root, cache string
	// embeds are the kept embedded files, and now what the run began with.
	embeds embeds
	now    snapshot
	path   string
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
	root, err := filepath.Abs(in.root)
	if err != nil {
		return memory{}, false
	}
	e := recallEmbeds(cache, root)
	now, ok := in.key(e, time.Time{}, nil)
	return memory{in: in, root: root, cache: cache, embeds: e, now: now, path: filepath.Join(cache, folder, in.check, now.key)}, ok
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

// remember records the pass under the key embedded gives, and deletes passes
// unused for 30 days. A file changed after start leaves the pass unrecorded.
func (m memory) remember(embedded func() (*embeds, error), start time.Time) {
	e, after, ok := m.after(embedded, start)
	if !ok {
		return
	}
	e.Settings, e.Go = after.settings, after.files.goSums
	keepEmbeds(m.cache, m.root, e)
	path := filepath.Join(m.cache, folder, m.in.check, after.key)
	dir := filepath.Dir(path)
	if os.MkdirAll(dir, 0o755) != nil {
		return
	}
	note, _ := json.Marshal(map[string]any{"check": m.in.check, "root": m.in.root, "modules": m.in.mods})
	save(path, append(note, '\n'))
	forget(dir, time.Now().Add(-unusedFor))
}

// after reads the repo again once the check ran, with the embeds it waits
// for. It is false when go list failed or a file changed after start.
func (m memory) after(embedded func() (*embeds, error), start time.Time) (embeds, snapshot, bool) {
	fresh, err := embedded()
	if err != nil {
		return embeds{}, snapshot{}, false
	}
	if fresh == nil {
		return m.embeds, m.now, m.still(start)
	}
	s, ok := m.in.key(*fresh, start, &m.now)
	return *fresh, s, ok && s.settled && s.files.sum == m.now.files.sum
}

// still reports whether the repo is as the run found it, reading stamps and
// folders but no file. Git must see the same edited paths the check reads,
// and the build the same other files, none written at or after start.
func (m memory) still(start time.Time) bool {
	paths, err := gitList(m.root, "ls-files", "-z", "-m", "-o", "--exclude-standard")
	if err != nil {
		return false
	}
	edited := keep(m.in.keys, files{known: map[string]bool{}}.changed(m.root, m.in.skip, paths))
	found, err := m.embeds.found(m.root, m.now.files)
	return err == nil && m.same(edited, found) &&
		writtenBefore(m.root, edited, start) && writtenBefore(m.root, found, start)
}

// same reports whether edited and found list what the run began with.
func (m memory) same(edited, found []string) bool {
	return slices.Equal(edited, m.now.files.edited) && slices.Equal(found, m.now.ignored)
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
