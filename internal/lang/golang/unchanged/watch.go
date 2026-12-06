package unchanged

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"hash"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/may-journal/fitness-runner/go/pkg/par"
)

// embeds is what go list last said of the embedded files. It is kept
// between runs, so go list runs only when a Go file may embed more.
type embeds struct {
	// Format is the key format the embeds were kept under, as files the
	// files of an older format leave out the tracked ones.
	Format string `json:"format"`
	// Files are the embedded files, by path from the repo root. Tracked ones
	// count here too, since the files go reads leave them out.
	Files []string `json:"files"`
	// Dirs hold an embedded file, so a file added to one may be embedded.
	Dirs []string `json:"dirs"`
	// Settings are go's settings and Go each Go file's hash when go list ran.
	Settings string            `json:"settings"`
	Go       map[string]string `json:"go"`
}

// pkg is what `go list -json` prints of one package, as far as embeds read.
type pkg struct {
	Dir                                         string
	EmbedFiles, TestEmbedFiles, XTestEmbedFiles []string
}

// listed asks go list for the packages of each module and keeps the files
// they embed. Every path from root counts, tracked or not, since a tracked
// one is no file Reads finds.
func (in input) listed(root string) (embeds, error) {
	outs, err := par.MapErr(context.Background(), len(in.mods), par.Processes(), func(_ context.Context, i int) (string, error) {
		return in.ask(filepath.Join(root, filepath.FromSlash(in.mods[i])), "list", "-e", "-json", "./...")
	})
	if err != nil {
		return embeds{}, err
	}
	files, dirs := map[string]bool{}, map[string]bool{}
	for _, out := range outs {
		if err := decoded(out, func(p pkg) {
			for _, name := range slices.Concat(p.EmbedFiles, p.TestEmbedFiles, p.XTestEmbedFiles) {
				rel, ok := relTo(root, filepath.Join(p.Dir, name))
				files[rel] = ok
				dirs[path.Dir(rel)] = ok
			}
		}); err != nil {
			return embeds{}, err
		}
	}
	return embeds{Format: format, Files: kept(files), Dirs: kept(dirs)}, nil
}

// decoded hands each package go list printed in out to each.
func decoded(out string, each func(pkg)) error {
	dec := json.NewDecoder(strings.NewReader(out))
	for {
		var p pkg
		if err := dec.Decode(&p); errors.Is(err, io.EOF) {
			return nil
		} else if err != nil {
			return err
		}
		each(p)
	}
}

// relTo is path from root with forward slashes, and false outside it.
func relTo(root, path string) (string, bool) {
	rel, err := filepath.Rel(root, path)
	return filepath.ToSlash(rel), err == nil && within(root, path)
}

// kept lists the keys of set whose value is true, in order.
func kept(set map[string]bool) []string {
	var out []string
	for k, ok := range set {
		if ok {
			out = append(out, k)
		}
	}
	slices.Sort(out)
	return out
}

// stale reports whether e may miss an embedded file. Go list never ran for
// this format, go's settings changed, or a changed Go file holds an embed
// line.
func (e embeds) stale(root string, f files, settings string) bool {
	return e.Go == nil || e.Format != format || e.Settings != settings || e.embedsMore(root, f)
}

// embedsMore reports whether a Go file that changed since e was kept holds
// an embed line.
func (e embeds) embedsMore(root string, f files) bool {
	for rel, sum := range f.goSums {
		if e.Go[rel] != sum && embedding(root, rel) {
			return true
		}
	}
	return false
}

// embedLine is what a Go file that embeds a file holds.
var embedLine = []byte("go:embed")

// embedding reports whether the Go file at rel holds an embed line, or
// cannot be read.
func embedding(root, rel string) bool {
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	return err != nil || bytes.Contains(data, embedLine)
}

// hash is the hash of the files found lists. It adds the names in each
// folder that holds an embedded file.
func (e embeds) hash(root string, f files) (sum string, found []string, err error) {
	h := sha256.New()
	for _, rel := range e.Dirs {
		write(h, rel, names(filepath.Join(root, filepath.FromSlash(rel))))
	}
	if found, err = e.found(root, f); err == nil {
		err = hashed(h, root, found)
	}
	return hex.EncodeToString(h.Sum(nil)), found, err
}

// found lists the files the build may read that Reads leaves out. These
// are the ones e embeds, tracked or not, and the ignored ones beside a Go
// file and in testdata.
func (e embeds) found(root string, f files) ([]string, error) {
	found := slices.Clone(e.Files)
	for _, dir := range f.packages() {
		loose, err := f.ignoredIn(root, dir, false)
		if err != nil {
			return nil, err
		}
		testdata, err := f.ignoredIn(root, path.Join(dir, "testdata"), true)
		if err != nil {
			return nil, err
		}
		found = append(append(found, loose...), testdata...)
	}
	return found, nil
}

// hashed writes each path in paths with what it holds to h.
func hashed(h hash.Hash, root string, paths []string) error {
	sums, err := sumAll(root, paths)
	write(h, paths...)
	write(h, sums...)
	return err
}

// packages lists the folders that hold a Go file git sees, in order.
func (f files) packages() []string {
	set := map[string]bool{}
	for rel := range f.goSums {
		set[path.Dir(rel)] = true
	}
	return kept(set)
}

// ignoredIn lists the files in the folder dir that git does not hash, and
// those in its subfolders too when deep. A missing folder holds none.
func (f files) ignoredIn(root, dir string, deep bool) ([]string, error) {
	w := walker{f: f, root: root, top: filepath.Join(root, filepath.FromSlash(dir)), deep: deep}
	err := filepath.WalkDir(w.top, w.visit)
	return w.found, err
}

// walker gathers the ignored files under top.
type walker struct {
	f         files
	root, top string
	deep      bool
	found     []string
}

// visit adds the walked path when it is an ignored file, and passes over a
// subfolder unless the walk is deep.
func (w *walker) visit(p string, d fs.DirEntry, err error) error {
	if err != nil {
		return skipMissing(err)
	}
	if d.IsDir() {
		return w.descend(p)
	}
	if rel, _ := relTo(w.root, p); !w.f.known[rel] {
		w.found = append(w.found, rel)
	}
	return nil
}

// descend tells the walk whether to enter the folder at p.
func (w *walker) descend(p string) error {
	if p != w.top && !w.deep {
		return filepath.SkipDir
	}
	return nil
}

// skipMissing passes over a path that does not exist and keeps any other error.
func skipMissing(err error) error {
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

// names lists the entries of the folder at path, or marks it absent.
func names(path string) string {
	entries, err := os.ReadDir(path)
	if err != nil {
		return "absent"
	}
	var out []string
	for _, e := range entries {
		out = append(out, e.Name())
	}
	return strings.Join(out, "\x00")
}

// writtenBefore reports whether every file in paths was last written before
// since.
func writtenBefore(root string, paths []string, since time.Time) bool {
	for _, rel := range paths {
		if info, err := os.Lstat(filepath.Join(root, filepath.FromSlash(rel))); err == nil && !info.ModTime().Before(since) {
			return false
		}
	}
	return true
}

// embedsPath is where the embeds of the repo at root are kept.
func embedsPath(cache, root string) string {
	name := sha256.Sum256([]byte(root))
	return filepath.Join(cache, folder, "embeds", hex.EncodeToString(name[:16])+".json")
}

// recallEmbeds reads the embeds kept for root, or none.
func recallEmbeds(cache, root string) embeds {
	var e embeds
	if data, err := os.ReadFile(embedsPath(cache, root)); err == nil {
		_ = json.Unmarshal(data, &e)
	}
	return e
}

// keepEmbeds writes e as the embeds of root.
func keepEmbeds(cache, root string, e embeds) {
	p := embedsPath(cache, root)
	data, err := json.Marshal(e)
	if err == nil && os.MkdirAll(filepath.Dir(p), 0o755) == nil {
		save(p, data)
	}
}
