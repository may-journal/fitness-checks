// cspell:ignore mvnw gradlew

package requirements

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

// standIns are the external programs tests replace with saved responses: gh,
// the JavaScript and Swift tools, the JDK, Java build tools and Docker.
var standIns = []string{"gh", "eslint", "prettier", "biome", "vitest", "swiftlint", "java", "mvn", "mvnw", "gradle", "gradlew", "docker"}

// The stand-ins answer from saved responses, as acceptance documents.
type response = acceptance.Response

var logCall = acceptance.LogCall

// replays is a test's stand-ins, with the environment that puts them first on
// PATH as env.
type replays struct {
	acceptance.Replays
	env []string
}

// standIn puts a stand-in for each named program first on PATH, answering from
// saved responses.
func standIn(t *testing.T, saved map[string][]response) replays {
	t.Helper()
	r := acceptance.StandIn(t, saved)
	return replays{Replays: r, env: r.Env}
}

// calls returns every call the named stand-in received, in order.
func (r replays) calls(name string) []string { return r.Calls(name) }

// called reports whether some call to name holds every want.
func (r replays) called(name string, want ...string) bool { return r.Called(name, want...) }

// count returns how many calls to name hold every want.
func (r replays) count(name string, want ...string) int { return r.Count(name, want...) }

// TestMain lets this test binary stand in for those programs. Run under one
// of their names, it answers from saved responses instead of running tests.
func TestMain(m *testing.M) {
	acceptance.ServeStandIns(standIns)
	if name := filepath.Base(os.Args[0]); strings.HasPrefix(name, timedPrefix) {
		os.Exit(timedCheck(name, os.Args[1:]))
	}
	acceptance.KeepHostGitOut()
	code := m.Run()
	for _, dir := range sharedDirs {
		_ = os.RemoveAll(dir)
	}
	os.Exit(code)
}

// sharedDirs are the folders that tests share, such as one build of every
// check, which TestMain removes once all tests end.
var sharedDirs []string

// sharedDirMu guards sharedDirs.
var sharedDirMu sync.Mutex

// keptDir is a folder in this checkout's ignored out folder that keeps
// builds between runs, so go links again only a changed program. Only
// scripts and go write there, out of go test's cache's sight.
func keptDir(name string) (string, error) {
	dir, err := filepath.Abs(filepath.Join("..", "out", "test-builds", name))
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
