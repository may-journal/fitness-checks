// Package requirements proves requirement 0001's release and CI scripts:
// they build, plan, tag, index, shard and measure the check programs. The
// tests start the scripts on copies of this checkout's commits. They read no
// doc, so go test's cache keeps them across a doc edit.
package requirements

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

// root is this checkout's top folder, seen from this package.
const root = "../.."

// scriptsDir is where the scripts start. Starting one in the top folder
// would read that folder, whose listing changes with each doc saved there.
const scriptsDir = root + "/scripts"

var (
	git     = acceptance.Git
	mustDo  = acceptance.MustDo
	execute = acceptance.Execute
)

// TestMain keeps the host's git config out of the copies, then removes the
// folders the tests share.
func TestMain(m *testing.M) {
	acceptance.KeepHostGitOut()
	code := m.Run()
	for _, dir := range sharedDirs {
		_ = os.RemoveAll(dir)
	}
	os.Exit(code)
}

// edgeCase is one case of an acceptance's table test: an edge case the
// acceptance covers, with the test that proves it.
type edgeCase struct {
	name string
	run  func(t *testing.T)
}

// runCases runs each case under its own name, inside the acceptance test.
func runCases(t *testing.T, cases []edgeCase) {
	t.Helper()
	mustDo(t, declaredInputs())
	for _, c := range cases {
		t.Run(c.name, c.run)
	}
}

// declaredInputs opens, once, every file the check programs and scripts
// these tests build and start read. Those children read them out of go
// test's sight, so an edit to one runs the tests again.
var declaredInputs = sync.OnceValue(func() error {
	err := acceptance.ReadBuildInputs(scriptsDir, "../cmd/...", "./...")
	scripts, globErr := filepath.Glob(filepath.Join(root, "scripts", "*"))
	return errors.Join(err, globErr, acceptance.ReadFiles(scripts...))
})

// sharedDirs are the folders that tests share, which TestMain removes once
// all tests end.
var sharedDirs []string

// sharedDirMu guards sharedDirs.
var sharedDirMu sync.Mutex

// keptDir is a folder in this checkout's ignored out folder that keeps
// builds between runs, so go links again only a changed program. Only
// scripts and go write there, out of go test's cache's sight.
func keptDir(name string) (string, error) {
	dir, err := filepath.Abs(filepath.Join(root, "out", "test-builds", name))
	if err == nil {
		err = os.MkdirAll(dir, 0o755)
	}
	return dir, err
}

// sharedDir makes a folder that lasts until every test ends.
func sharedDir(pattern string) (string, error) {
	dir, err := os.MkdirTemp("", pattern)
	if err == nil {
		sharedDirMu.Lock()
		sharedDirs = append(sharedDirs, dir)
		sharedDirMu.Unlock()
	}
	return dir, err
}

// checkFolders lists the check folders of the repo at dir, such as
// cmd/fitness-check-gofmt.
func checkFolders(t *testing.T, dir string) []string {
	t.Helper()
	folders, err := filepath.Glob(filepath.Join(dir, "cmd", "fitness-check-*"))
	mustDo(t, err)
	if len(folders) == 0 {
		t.Fatal("no check folders under cmd")
	}
	return folders
}
