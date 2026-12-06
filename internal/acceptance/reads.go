package acceptance

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

// ReadsOnly builds check and fails t unless its --describe answer requires
// no whole repo, reaches read and leaves out unread. The runner then starts
// it again only when a file its patterns find changes.
func ReadsOnly(t *testing.T, check, read, unread string) {
	t.Helper()
	// Go starts in the check's folder, since the top folder's listing
	// changes with each doc saved there.
	folder := filepath.Join(moduleRoot(t), "cmd", checkkit.BinPrefix+check)
	program := filepath.Join(t.TempDir(), checkkit.BinPrefix+check)
	build := exec.Command("go", "build", "-o", program, ".")
	build.Dir = folder
	MustDo(t, ReadBuildInputs(build.Dir, "."))
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build %s: %v\n%s", check, err, out)
	}
	out, err := exec.Command(program, "--describe").Output()
	MustDo(t, err)
	var d checkkit.Describe
	MustDo(t, json.Unmarshal(out, &d))
	if checkkit.Requiring(checkkit.Effective(d), checkkit.RequiresRepo) {
		t.Errorf("%s requires the whole repo, so an edit to any file starts it again", check)
	}
	p, err := checkkit.PatternsOf(d)
	MustDo(t, err)
	if !p.Matches(read) {
		t.Errorf("%s leaves out %s, a file it reads", check, read)
	}
	if p.Matches(unread) {
		t.Errorf("%s reaches %s, a file it never reads", check, unread)
	}
}
