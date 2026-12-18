package requirements

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

// failingExample is where a check folder keeps the example it fails.
const failingExample = "testdata/failing.txtar"

// firstFindingOnly are the checks that stop at their first finding, so one
// finding is all their example can show.
var firstFindingOnly = map[string]string{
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
	folders, err := filepath.Glob(filepath.Join("..", "cmd", "fitness-check-*"))
	mustDo(t, err)
	for _, folder := range folders {
		check := strings.TrimPrefix(filepath.Base(folder), "fitness-check-")
		path := filepath.Join(folder, failingExample)
		_, statErr := os.Stat(path)
		if why, ok := noExample[check]; ok {
			t.Run("0018.1.4 "+check+" says why it ships no example", func(t *testing.T) {
				if why == "" || statErr == nil {
					t.Errorf("%s is listed with no example, yet it says no reason or ships %s", check, failingExample)
				}
			})
			continue
		}
		t.Run("0018.1.2 "+check+" holds a failing example", func(t *testing.T) {
			if statErr != nil {
				t.Fatalf("cmd/%s holds no failing example at %s", filepath.Base(folder), failingExample)
			}
		})
		t.Run(caseName(check), func(t *testing.T) {
			t.Parallel()
			ex, err := acceptance.LoadFailing(path)
			mustDo(t, err)
			out, report := acceptance.RunFailing(t, check, ex)
			judgeFailing(t, check, out, report)
		})
	}
}

// caseName names check's run case for the acceptance it proves.
func caseName(check string) string {
	if _, ok := firstFindingOnly[check]; ok {
		return "0018.1.3 " + check + " alone fails its example once"
	}
	return "0018.1.1 " + check + " alone fails its example"
}

// judgeFailing fails t unless check alone failed, with two or more findings,
// or one for a check that stops at its first.
func judgeFailing(t *testing.T, check, out string, report acceptance.Report) {
	t.Helper()
	least := 2
	if _, ok := firstFindingOnly[check]; ok {
		least = 1
	}
	ran := false
	for _, c := range report.Checks {
		switch {
		case c.Name == check:
			ran = true
			if c.OK || c.ErrorLines < least {
				t.Errorf("%s passed its example or found fewer than %d things, %d:\n%s", check, least, c.ErrorLines, out)
			}
		case !c.OK:
			t.Errorf("%s's example also fails %s:\n%s", check, c.Name, out)
		}
	}
	if !ran {
		t.Errorf("%s did not run on its example:\n%s", check, out)
	}
}
