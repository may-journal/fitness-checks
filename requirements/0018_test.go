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

func Test0018_1(t *testing.T) {
	t.Parallel()
	folders, err := filepath.Glob(filepath.Join("..", "cmd", "fitness-check-*"))
	mustDo(t, err)
	for _, folder := range folders {
		check := strings.TrimPrefix(filepath.Base(folder), "fitness-check-")
		path := filepath.Join(folder, failingExample)
		t.Run("0018.1.2 "+check+" holds a failing example", func(t *testing.T) {
			if _, err := os.Stat(path); err != nil {
				t.Errorf("cmd/%s holds no failing example at %s", filepath.Base(folder), failingExample)
			}
		})
		t.Run("0018.1.1 "+check+" alone fails its example", func(t *testing.T) {
			t.Parallel()
			ex, err := acceptance.LoadFailing(path)
			mustDo(t, err)
			out, report := acceptance.RunFailing(t, ex)
			judgeFailing(t, check, out, report)
		})
	}
}

// judgeFailing fails t unless check alone failed, with two or more findings.
func judgeFailing(t *testing.T, check, out string, report acceptance.Report) {
	t.Helper()
	ran := false
	for _, c := range report.Checks {
		switch {
		case c.Name == check:
			ran = true
			if c.OK || c.ErrorLines < 2 {
				t.Errorf("%s passed its example or found fewer than two things, %d:\n%s", check, c.ErrorLines, out)
			}
		case !c.OK:
			t.Errorf("%s's example also fails %s:\n%s", check, c.Name, out)
		}
	}
	if !ran {
		t.Errorf("%s did not run on its example:\n%s", check, out)
	}
}

func Test0018_2(t *testing.T) {
	t.Parallel()
	runCases(t, []edgeCase{
		{"0018.2 the failing example ships beside the programs", func(t *testing.T) {
			t.Parallel()
			got, err := os.ReadFile(filepath.Join(sampleReleased(t), "fitness-check-alpha-v1.2.3.failing.txtar"))
			mustDo(t, err)
			if string(got) != "-- README.md --\n# Alpha\n" {
				t.Errorf("the release ships %q as alpha's failing example", got)
			}
		}},
	})
}
