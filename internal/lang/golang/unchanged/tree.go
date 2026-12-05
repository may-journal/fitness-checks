package unchanged

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/may-journal/fitness-runner/go/pkg/par"
)

// maxFiles is the most files a repo may hold and still be remembered. Past
// it, reading the repo costs more than go's own caches save.
const maxFiles = 20000

// errTooLarge is the error for a repo past maxFiles.
var errTooLarge = errors.New("the repo holds too many files to read on each run")

// hashedBelow is the size from which a file counts by its size and write
// time, as git knows a file. Hashing build output would cost too much.
const hashedBelow = 1 << 20

// goFiles end the names of the files go itself reads to pick what to build,
// which are hashed at any size.
var goFiles = []string{".go", "go.mod", "go.sum", "go.work", "go.work.sum"}

// entry is one file, folder or link under the repo.
type entry struct {
	rel  string
	mode fs.FileMode
	// stamp is the size and write time of a file too large to hash.
	stamp string
}

// tree is the hash of every file under root but its .git and skip, by path,
// mode and content. It reads ignored files too, since a test or an
// embed may read any file.
func tree(root, skip string) (string, error) {
	l := lister{root: root, skip: skip}
	if err := filepath.WalkDir(root, l.visit); err != nil {
		return "", err
	}
	sums, err := par.MapErr(context.Background(), len(l.entries), par.Processes(), func(_ context.Context, i int) (string, error) {
		return l.entries[i].sum(root)
	})
	if err != nil {
		return "", err
	}
	h := sha256.New()
	for i, e := range l.entries {
		write(h, e.rel, e.mode.String(), sums[i])
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// lister collects the entries under root, in the fixed order of a walk.
type lister struct {
	root, skip string
	entries    []entry
}

// visit adds the walked path to l, and leaves out root's own .git and skip.
func (l *lister) visit(path string, d fs.DirEntry, err error) error {
	if err != nil {
		return err
	}
	if path == filepath.Join(l.root, ".git") || path == l.skip {
		return leftOut(d)
	}
	return l.add(path, d)
}

// leftOut tells a walk to pass over d, with all it holds when a folder.
func leftOut(d fs.DirEntry) error {
	if d.IsDir() {
		return filepath.SkipDir
	}
	return nil
}

// add describes the file, folder or link at path as one more entry of l.
func (l *lister) add(path string, d fs.DirEntry) error {
	info, err := d.Info()
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(l.root, path)
	if err != nil {
		return err
	}
	e := entry{rel: filepath.ToSlash(rel), mode: info.Mode()}
	if stamped(info) {
		e.stamp = fmt.Sprintf("%d@%d", info.Size(), info.ModTime().UnixNano())
	}
	if l.entries = append(l.entries, e); len(l.entries) > maxFiles {
		return errTooLarge
	}
	return nil
}

// stamped reports whether the file counts by its size and write time: a
// file of hashedBelow or more that is none of goFiles.
func stamped(info fs.FileInfo) bool {
	return info.Mode().IsRegular() && info.Size() >= hashedBelow &&
		!slices.ContainsFunc(goFiles, func(end string) bool { return strings.HasSuffix(info.Name(), end) })
}

// sum is what e holds: a file's content hash or stamp, or a link's target.
// A folder holds nothing, since its name and mode say it all.
func (e entry) sum(root string) (string, error) {
	path := filepath.Join(root, filepath.FromSlash(e.rel))
	switch {
	case e.stamp != "":
		return e.stamp, nil
	case e.mode.IsRegular():
		return fileHash(path)
	case e.mode&fs.ModeSymlink != 0:
		return link(root, path)
	default:
		return "", nil
	}
}

// link is the target of the link at path. It is an error when the link
// leads out of root, where no key reads what it points at.
func link(root, path string) (string, error) {
	target, err := os.Readlink(path)
	if err == nil && !within(root, join(filepath.Dir(path), target)) {
		err = fmt.Errorf("%s links outside the repo", path)
	}
	return target, err
}
