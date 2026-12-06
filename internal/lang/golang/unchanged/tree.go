// cspell:ignore swigcxx syso

package unchanged

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/may-journal/fitness-runner/go/pkg/par"
)

// maxFiles is the most files a run may have to read itself and still be
// remembered. Past it, reading them costs more than go's own caches save.
const maxFiles = 20000

// errTooLarge is the error for a repo past maxFiles.
var errTooLarge = errors.New("the repo holds too many changed files to read on each run")

// hashedBelow is the size from which a file counts by its size and write
// time, as git knows a file. Hashing build output would cost too much.
const hashedBelow = 1 << 20

// Reads finds the sources, module files, vendor list and testdata go builds
// from, and watch.go keys the embedded files no pattern names. Tests may read any
// file, so only a check that runs no test, such as go vet, keys just these.
var Reads = regexp.MustCompile(`\.(go|c|cc|cxx|cpp|h|hh|hpp|hxx|m|s|S|sx|f|F|for|f90|swig|swigcxx|syso)$|\.mod$|(^|/)(go\.sum|go\.work|go\.work\.sum|vendor/modules\.txt)$|(^|/)testdata/`)

// read reports whether the check reads rel: any path for nil reads, else
// one reads finds.
func read(reads *regexp.Regexp, rel string) bool {
	return reads == nil || reads.MatchString(rel)
}

// keep keeps the paths the check reads.
func keep(reads *regexp.Regexp, paths []string) []string {
	return slices.DeleteFunc(paths, func(rel string) bool { return !read(reads, rel) })
}

// goFiles end the names of the files go itself reads to pick what to build,
// which are hashed at any size.
var goFiles = []string{".go", "go.mod", "go.sum", "go.work", "go.work.sum"}

// files is what git knows of the repo: its hash and every path it covers.
type files struct {
	sum string
	// known holds each tracked or untracked path, which git already hashes.
	known map[string]bool
	// goSums holds each Go file's blob hash, or its content hash when changed.
	goSums map[string]string
	// edited lists the modified and untracked paths git printed.
	edited []string
}

// tree hashes the files git sees under root but skip that the check reads,
// as reads finds them. It reads only a modified or untracked file, since git
// keeps a hash of each tracked one.
func tree(root, skip string, reads *regexp.Regexp) (files, error) {
	lists, err := par.MapErr(context.Background(), 2, 2, func(_ context.Context, i int) ([]string, error) {
		if i == 0 {
			return gitList(root, "ls-files", "-s", "-z")
		}
		return gitList(root, "ls-files", "-z", "-m", "-o", "--exclude-standard")
	})
	if err != nil {
		return files{}, err
	}
	f := files{known: map[string]bool{}, goSums: map[string]string{}}
	h := sha256.New()
	staged, err := f.index(root, lists[0], reads)
	if err == nil {
		write(h, staged...)
		f.edited = keep(reads, f.changed(root, skip, lists[1]))
		err = f.hashChanged(h, root, f.edited)
	}
	f.sum = hex.EncodeToString(h.Sum(nil))
	return f, err
}

// hashChanged writes each changed path with what it holds to h.
func (f files) hashChanged(h hash.Hash, root string, changed []string) error {
	if len(changed) > maxFiles {
		return errTooLarge
	}
	sums, err := sumAll(root, changed)
	for i := range sums {
		write(h, changed[i], sums[i])
		f.noteGo(changed[i], sums[i])
	}
	return err
}

// gitList runs git in root and splits what it prints at each NUL.
func gitList(root string, args ...string) ([]string, error) {
	out, err := exec.Command("git", append([]string{"-C", root}, args...)...).Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00"), nil
}

// symlinkMode is the mode git gives a tracked link.
const symlinkMode = "120000"

// index records each entry `git ls-files -s` printed, and returns as mode,
// blob, stage and path those the check reads. A tracked link must stay
// inside root.
func (f files) index(root string, lines []string, reads *regexp.Regexp) ([]string, error) {
	var out []string
	for _, line := range lines {
		meta, rel, ok := strings.Cut(line, "\t")
		if !ok {
			continue
		}
		if err := f.indexed(root, meta, rel); err != nil {
			return nil, err
		}
		if read(reads, rel) {
			out = append(out, meta, rel)
		}
	}
	return out, nil
}

// indexed notes the tracked path rel with its meta, and is an error for a
// link that leads out of root.
func (f files) indexed(root, meta, rel string) error {
	f.known[rel] = true
	if fields := strings.Fields(meta); len(fields) == 3 {
		f.noteGo(rel, fields[1])
	}
	if !strings.HasPrefix(meta, symlinkMode+" ") {
		return nil
	}
	if _, err := link(root, filepath.Join(root, filepath.FromSlash(rel))); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// noteGo records sum as the hash of rel when it names a Go file, and drops
// a deleted one.
func (f files) noteGo(rel, sum string) {
	switch {
	case !strings.HasSuffix(rel, ".go"):
	case sum == "deleted":
		delete(f.goSums, rel)
	default:
		f.goSums[rel] = sum
	}
}

// changed returns the modified and untracked paths git printed, once each
// and sorted, leaving out skip.
func (f files) changed(root, skip string, paths []string) []string {
	var out []string
	for _, rel := range paths {
		if rel == "" || under(filepath.Join(root, filepath.FromSlash(rel)), skip) {
			continue
		}
		f.known[rel] = true
		out = append(out, rel)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// under reports whether path is skip or below it.
func under(path, skip string) bool {
	return skip != "" && within(skip, path)
}

// sumAll hashes each path under root side by side.
func sumAll(root string, paths []string) ([]string, error) {
	return par.MapErr(context.Background(), len(paths), par.Processes(), func(_ context.Context, i int) (string, error) {
		return sumPath(root, paths[i])
	})
}

// sumPath is the mode and content hash of the file at rel, or its size and
// write time when large. A link gives its target and a deleted file a mark.
func sumPath(root, rel string) (string, error) {
	path := filepath.Join(root, filepath.FromSlash(rel))
	info, err := os.Lstat(path)
	switch {
	case os.IsNotExist(err):
		return "deleted", nil
	case err != nil:
		return "", err
	}
	return sumInfo(root, path, info)
}

// sumInfo is what the file at path holds, as sumPath says, given its info.
func sumInfo(root, path string, info fs.FileInfo) (string, error) {
	switch {
	case info.Mode()&fs.ModeSymlink != 0:
		target, err := link(root, path)
		return "link:" + target, err
	case !info.Mode().IsRegular():
		return info.Mode().String(), nil
	case large(info):
		return fmt.Sprintf("%s:%d@%d", info.Mode(), info.Size(), info.ModTime().UnixNano()), nil
	}
	sum, err := fileHash(path)
	return info.Mode().String() + ":" + sum, err
}

// large reports whether the file counts by its size and write time: a file
// of hashedBelow or more that is none of goFiles.
func large(info fs.FileInfo) bool {
	return info.Size() >= hashedBelow &&
		!slices.ContainsFunc(goFiles, func(end string) bool { return strings.HasSuffix(info.Name(), end) })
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
