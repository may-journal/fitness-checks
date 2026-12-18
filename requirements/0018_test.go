package requirements

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

// failingExample is where a check folder keeps the example it fails.
const failingExample = "testdata/failing.txtar"

// firstFindingOnly are the checks that stop at their first finding, so one
// finding is all their example can show.
var firstFindingOnly = map[string]string{
	"fix-has-failing-test": "it judges one pull request and gives one finding",
	"node-version":         "it reads one .nvmrc and judges one running Node",
	"no-inline-scripts":    "it gives one reason per Bash command",
	"release-changelog":    "it stops at the first disagreement between the manifest and version.txt",
	"vitest-coverage-full": "it reports the first coverage setting below full",
}

// noExample are the checks no repo can make fail offline, and why.
var noExample = map[string]string{
	"architecture-model-java": "the Java layout reader reports no errors, so the check has nothing to fail on",
	"dependency-currency":     "it asks the npm registry over HTTP, which an example repo cannot answer",
	"issue-checklist":         "its closing test never holds for a body a local run pipes, so it judges none",
	"local-branch":            "the engine runs it against a live GitHub pull request",
	"read-repo-first":         "it prints a reminder and always passes",
	"workflow-ref-exists":     "it asks GitHub's GraphQL API over HTTP, which an example repo cannot answer",
}

func Test0018_1(t *testing.T) {
	t.Parallel()
	runCases(t, []edgeCase{
		{"0018.1.1 each check alone fails its example twice or more", func(t *testing.T) {
			t.Parallel()
			eachExample(t, func(check string) bool { return firstFindingOnly[check] == "" }, 2)
		}},
		{"0018.1.2 each check folder holds a failing example", func(t *testing.T) {
			t.Parallel()
			for check, path := range exampleFolders(t) {
				if _, err := os.Stat(path); err != nil && noExample[check] == "" {
					t.Errorf("cmd/fitness-check-%s holds no failing example at %s", check, failingExample)
				}
			}
		}},
		{"0018.1.3 a check that stops at its first finding fails its example once", func(t *testing.T) {
			t.Parallel()
			folders := exampleFolders(t)
			for check := range firstFindingOnly {
				if _, ok := folders[check]; !ok {
					t.Errorf("%s is listed as stopping at one finding, but cmd holds no such check", check)
				}
			}
			eachExample(t, func(check string) bool { return firstFindingOnly[check] != "" }, 1)
		}},
		{"0018.1.4 a check with no example says why", func(t *testing.T) {
			t.Parallel()
			folders := exampleFolders(t)
			for check := range noExample {
				if _, ok := folders[check]; !ok {
					t.Errorf("%s is listed with no example, but cmd holds no such check", check)
				}
				if _, err := os.Stat(folders[check]); err == nil {
					t.Errorf("%s ships %s, so it no longer belongs with the checks that cannot have one", check, failingExample)
				}
			}
		}},
	})
}

// exampleFolders maps each check under cmd to its failing example's path.
func exampleFolders(t *testing.T) map[string]string {
	t.Helper()
	folders, err := filepath.Glob(filepath.Join("..", "cmd", "fitness-check-*"))
	mustDo(t, err)
	paths := map[string]string{}
	for _, folder := range folders {
		paths[strings.TrimPrefix(filepath.Base(folder), "fitness-check-")] = filepath.Join(folder, failingExample)
	}
	return paths
}

// eachExample runs the example of each picked check as its own case. It wants
// that check alone to fail, with least findings or more.
func eachExample(t *testing.T, picked func(string) bool, least int) {
	t.Helper()
	for check, path := range exampleFolders(t) {
		if !picked(check) || noExample[check] != "" {
			continue
		}
		t.Run(check, func(t *testing.T) {
			t.Parallel()
			ex, err := acceptance.LoadFailing(path)
			mustDo(t, err)
			for name := range ex.StandIns {
				if !slices.Contains(standIns, name) {
					t.Fatalf("%s stands in for %s, which this test binary cannot answer as", check, name)
				}
			}
			out, report := acceptance.RunFailing(t, check, ex)
			judgeFailing(t, check, least, out, report)
		})
	}
}

// judgeFailing fails t unless check alone failed, with least findings or more.
func judgeFailing(t *testing.T, check string, least int, out string, report acceptance.Report) {
	t.Helper()
	i := slices.IndexFunc(report.Checks, func(c acceptance.CheckRun) bool { return c.Name == check })
	switch {
	case i < 0:
		t.Errorf("%s did not run on its example:\n%s", check, out)
	case report.Checks[i].OK || report.Checks[i].ErrorLines < least:
		c := report.Checks[i]
		t.Errorf("%s passed its example or found fewer than %d things, %d:\n%s", check, least, c.ErrorLines, out)
	}
	for _, c := range report.Checks {
		alsoFails(t, check, c.Name, c.OK, out)
	}
}

// alsoFails fails t when other, a check besides the example's, failed too.
func alsoFails(t *testing.T, check, other string, ok bool, out string) {
	t.Helper()
	if !ok && other != check {
		t.Errorf("%s's example also fails %s:\n%s", check, other, out)
	}
}
