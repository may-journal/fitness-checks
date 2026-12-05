// cspell:ignore modfile

package unchanged

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/may-journal/fitness-runner/go/pkg/lang/golang/toolchain"
)

// ask runs go with args in dir, in the environment the check runs go in,
// and returns what it printed.
func (in input) ask(dir string, args ...string) (string, error) {
	cmd := exec.Command(in.bin, args...)
	cmd.Dir, cmd.Env = dir, toolchain.CleanEnv(os.Environ())
	out, err := cmd.Output()
	return string(out), err
}

// unfollowed are the go flags no key can follow. Two swap the files a build
// reads for others, and count turns go's own test cache off to run each time.
var unfollowed = []string{"modfile", "overlay", "count"}

// inside is an error when the module in dir reads code outside root or asks
// for a run each time. A flag, a workspace or a replaced module can do so.
func (in input) inside(root, dir, flags, work string) error {
	if err := redirected(flags); err != nil {
		return err
	}
	local, err := in.reads(dir, work)
	if err != nil {
		return err
	}
	// go names folders by their real path, so root is compared by its own.
	real := resolved(root)
	for _, path := range local {
		if !within(real, resolved(path)) {
			return fmt.Errorf("%s is outside the repo", path)
		}
	}
	return nil
}

// resolved is path with every link in it followed, or path when it has none
// to follow.
func resolved(path string) string {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		return real
	}
	return path
}

// redirected is an error when flags hold one of unfollowed.
func redirected(flags string) error {
	for _, flag := range strings.Fields(flags) {
		name, _, _ := strings.Cut(strings.TrimLeft(flag, "-"), "=")
		if slices.Contains(unfollowed, name) {
			return fmt.Errorf("GOFLAGS holds -%s", name)
		}
	}
	return nil
}

// within reports whether path is root or below it.
func within(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// reads lists the folders the module in dir builds from besides itself. Its
// go.mod may replace modules with some, and the workspace work names more.
func (in input) reads(dir, work string) ([]string, error) {
	local, err := in.replaced(dir)
	if err != nil || work == "" || work == "off" {
		return local, err
	}
	used, err := in.edited(filepath.Dir(work), "work", "edit", "-json", work)
	return append(append(local, work), used...), err
}

// replaced lists the folders the go.mod in dir replaces modules with. Only
// a go.mod holding the word replace is worth asking go to parse.
func (in input) replaced(dir string) ([]string, error) {
	data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil || !bytes.Contains(data, []byte("replace")) {
		return nil, err
	}
	return in.edited(dir, "mod", "edit", "-json")
}

// modFile is what `go mod edit -json` and `go work edit -json` print, as far
// as it names folders.
type modFile struct {
	Use []struct {
		DiskPath string
	}
	Replace []struct {
		New struct {
			Path, Version string
		}
	}
}

// edited lists the folders named in the file go prints as JSON for args. It
// runs go in dir, the folder of that file.
func (in input) edited(dir string, args ...string) ([]string, error) {
	out, err := in.ask(dir, args...)
	if err != nil {
		return nil, err
	}
	var file modFile
	if err := json.Unmarshal([]byte(out), &file); err != nil {
		return nil, err
	}
	return file.folders(dir), nil
}

// folders lists the folders f names, as a file in base names them.
func (f modFile) folders(base string) []string {
	var dirs []string
	for _, use := range f.Use {
		dirs = append(dirs, join(base, use.DiskPath))
	}
	for _, r := range f.Replace {
		// A replacement with a version comes from go's module cache.
		if r.New.Version == "" {
			dirs = append(dirs, join(base, r.New.Path))
		}
	}
	return dirs
}

// join is path as a file in base names it: absolute, or below base.
func join(base, path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(base, filepath.FromSlash(path))
}
