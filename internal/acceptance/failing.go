package acceptance

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"os"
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
	// Message is the commit message, "docs(readme): add readme" by default.
	Message string `json:"message"`
	// Staged names files left staged on top of the commit of the rest, as a
	// commit about to be made. The suite then judges only staged files.
	Staged []string `json:"staged"`
	// Blob names one of Files to pipe to `fitness --blob -`, judged as the
	// path As names, instead of writing it into the repo.
	Blob string `json:"blob"`
	As   string `json:"as"`
	// Env adds KEY=value lines to the run's environment.
	Env []string `json:"env"`
	// StandIns are saved answers for the programs a check calls, such as gh.
	StandIns map[string][]Response `json:"standIns"`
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

// RunFailing builds the example repo, runs the suite on it as its manifest
// says, and returns what the suite printed and its report.
func RunFailing(t *testing.T, ex Failing) (string, Report) {
	t.Helper()
	Installer(t)
	repo := t.TempDir()
	Commit(t, repo, ex.split(func(name string) bool { return name != ex.Blob && !slices.Contains(ex.Staged, name) }),
		cmp.Or(ex.Message, "docs(readme): add readme"))
	if staged := ex.split(func(name string) bool { return slices.Contains(ex.Staged, name) }); len(staged) > 0 {
		Write(t, repo, staged)
		Git(t, repo, "add", "-A")
	}
	env := ex.Env
	if len(ex.StandIns) > 0 {
		env = append(env, StandIn(t, ex.StandIns).Env...)
	}
	report := filepath.Join(t.TempDir(), "report.json")
	out, _ := Piped(t, repo, ex.Files[ex.Blob], env, ex.args(report)...)
	raw, err := os.ReadFile(report)
	if err != nil {
		t.Fatalf("fitness wrote no report: %v\n%s", err, out)
	}
	var r Report
	MustDo(t, json.Unmarshal(raw, &r))
	return out, r
}

// split is the files of ex whose names keep holds.
func (ex Failing) split(keep func(string) bool) map[string]string {
	files := maps.Clone(ex.Files)
	maps.DeleteFunc(files, func(name, _ string) bool { return !keep(name) })
	return files
}

// args are the fitness arguments that run the whole suite on ex, writing the
// JSON report to report. A run with staged files judges only those.
func (ex Failing) args(report string) []string {
	args := []string{"--json=" + report, "--policy=external"}
	switch {
	case ex.Blob != "":
		return append(args, "--blob", "-", "--as", ex.As)
	case len(ex.Staged) > 0:
		return args
	}
	return append(args, "--all")
}
