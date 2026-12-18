package acceptance

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"golang.org/x/tools/txtar"
)

// ManifestName is the archive file that says how to run a failing example.
// It is never written into the example repo.
const ManifestName = ".fitness-example.json"

// Failing is a check's failing example: a whole repo, and how to run the
// suite on it.
type Failing struct {
	// Files are the repo's files, by repo-relative path.
	Files map[string]string
	Manifest
}

// Manifest says how to run a failing example. Every field may be left out.
type Manifest struct {
	// Commits are earlier commits, oldest first, each of the files it names.
	// The last commit holds every other file.
	Commits []Earlier `json:"commits"`
	// Message is the last commit's message, "docs(readme): add readme" by default.
	Message string `json:"message"`
	// Origin points origin/main at the first commit, the branch's base.
	Origin bool `json:"origin"`
	// Staged names files left staged on top of the last commit, as a commit
	// about to be made. The suite then judges only staged files.
	Staged []string `json:"staged"`
	// Blob names one of Files to pipe to `fitness --blob -`, judged as the
	// path As names, instead of writing it into the repo.
	Blob string `json:"blob"`
	As   string `json:"as"`
	// Args, when set, runs the check alone with these arguments, for a check
	// that judges nothing without them.
	Args []string `json:"args"`
	// Env adds KEY=value lines to the run's environment.
	Env []string `json:"env"`
	// StandIns are saved answers for the programs a check calls, such as gh.
	StandIns map[string][]Response `json:"standIns"`
}

// Earlier is one earlier commit: its message and the files it adds.
type Earlier struct {
	Message string   `json:"message"`
	Files   []string `json:"files"`
}

// LoadFailing reads the txtar archive at path into a Failing example.
func LoadFailing(path string) (Failing, error) {
	archive, err := txtar.ParseFile(path)
	if err != nil {
		return Failing{}, err
	}
	ex := Failing{Files: map[string]string{}}
	for _, f := range archive.Files {
		if f.Name != ManifestName {
			ex.Files[f.Name] = string(f.Data)
		} else if err := json.Unmarshal(f.Data, &ex.Manifest); err != nil {
			return Failing{}, fmt.Errorf("%s: %s: %w", path, ManifestName, err)
		}
	}
	return ex, nil
}

// Report is the part of a `fitness --json` report a failing example reads.
type Report struct {
	Checks []struct {
		Name       string `json:"name"`
		OK         bool   `json:"ok"`
		ErrorLines int    `json:"errorLines"`
	} `json:"checks"`
}

// RunFailing builds the example repo, runs the suite on it, or check alone
// when the manifest gives arguments, and returns what fitness printed and its
// report.
func RunFailing(t *testing.T, check string, ex Failing) (string, Report) {
	t.Helper()
	Installer(t)
	repo := ex.repo(t)
	env := ex.Env
	if len(ex.StandIns) > 0 {
		env = append(env, StandIn(t, ex.StandIns).Env...)
	}
	report := filepath.Join(t.TempDir(), "report.json")
	out, _ := Piped(t, repo, ex.Files[ex.Blob], env, ex.args(check, report)...)
	raw, err := os.ReadFile(report)
	if err != nil {
		t.Fatalf("fitness wrote no report: %v\n%s", err, out)
	}
	var r Report
	MustDo(t, json.Unmarshal(raw, &r))
	return out, r
}

// repo commits ex's earlier commits, then the rest, and stages its staged
// files, returning the repo's folder.
func (ex Failing) repo(t *testing.T) string {
	t.Helper()
	repo := t.TempDir()
	placed := []string{ex.Blob}
	for _, c := range ex.Commits {
		Commit(t, repo, ex.split(func(name string) bool { return slices.Contains(c.Files, name) }), c.Message)
		placed = append(placed, c.Files...)
	}
	last := func(name string) bool { return !slices.Contains(placed, name) && !slices.Contains(ex.Staged, name) }
	if len(ex.Commits) == 0 || len(ex.split(last)) > 0 {
		Commit(t, repo, ex.split(last), cmp.Or(ex.Message, "docs(readme): add readme"))
	}
	if ex.Origin {
		Git(t, repo, "update-ref", "refs/remotes/origin/main", "HEAD~"+fmt.Sprint(commits(t, repo)-1))
	}
	if staged := ex.split(func(name string) bool { return slices.Contains(ex.Staged, name) }); len(staged) > 0 {
		Write(t, repo, staged)
		Git(t, repo, "add", "-A")
	}
	return repo
}

// commits is how many commits HEAD holds.
func commits(t *testing.T, repo string) int {
	t.Helper()
	out, err := exec.Command("git", "-C", repo, "rev-list", "--count", "HEAD").Output()
	MustDo(t, err)
	var n int
	_, err = fmt.Sscan(string(out), &n)
	MustDo(t, err)
	return n
}

// split is the files of ex whose names keep holds.
func (ex Failing) split(keep func(string) bool) map[string]string {
	files := maps.Clone(ex.Files)
	maps.DeleteFunc(files, func(name, _ string) bool { return !keep(name) })
	return files
}

// args are the fitness arguments for ex, writing the JSON report to report.
// The suite runs whole, on staged files only when ex stages some, unless ex
// pipes a blob or runs check alone with arguments.
func (ex Failing) args(check, report string) []string {
	args := []string{"--json=" + report}
	switch {
	case ex.Blob != "":
		return append(args, "--blob", "-", "--as", ex.As)
	case len(ex.Args) > 0:
		return append(append(args, check), ex.Args...)
	case len(ex.Staged) > 0:
		return append(args, "--policy=external")
	}
	return append(args, "--policy=external", "--all")
}
