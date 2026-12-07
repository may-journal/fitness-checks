// Package requirements proves the issue-kind-label check's
// docs/requirements as a user meets them. Each test runs the installer at
// FITNESS_INSTALL in a copied example repo, piping an issue's title and
// labels as the runner gives them.
package requirements

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

func TestMain(m *testing.M) {
	acceptance.Main(m)
}

func Test0001_1(t *testing.T) {
	t.Parallel()
	t.Run("a prefix without its label fails with the next step", func(t *testing.T) {
		t.Parallel()
		out, code := judge(t, nil, "[Plan] Short name", "question")
		acceptance.Sees(t, out, code, 1, "Issue-check judges issues by label, so this [Plan] is never checked. Add the Plan label, or drop the [Plan] prefix.")
	})
	t.Run("a label without its prefix fails with the next step", func(t *testing.T) {
		t.Parallel()
		out, code := judge(t, nil, "Short name", "Plan")
		acceptance.Sees(t, out, code, 1, "the Plan label needs a title that starts with [Plan]. Rename it to `[Plan] Short name`, or swap the label for the kind it is.")
		out, code = judge(t, nil, "[Epic] Short name", "Plan")
		acceptance.Sees(t, out, code, 1, "this [Epic] is never checked", "the Plan label needs a title that starts with [Plan]")
	})
}

func Test0001_2(t *testing.T) {
	t.Parallel()
	t.Run("a matching title passes", func(t *testing.T) {
		t.Parallel()
		for _, kind := range []string{"Plan", "Epic", "ADR"} {
			out, code := judge(t, nil, "["+kind+"] Short name", kind, "fitness-valid")
			acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		}
		out, code := judge(t, nil, "[Plan]: Short name", "plan")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("a label that names no kind passes", func(t *testing.T) {
		t.Parallel()
		out, code := judge(t, nil, "The app crashes on launch", "bug")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
}

// bug is an issue template titled `[Bug]` with the Bug label.
const bug = "---\nname: Bug\ntitle: \"[Bug] Short name\"\nlabels: Bug\n---\n\n> REPLACE-ME\n"

func Test0001_3(t *testing.T) {
	t.Parallel()
	t.Run("a template's prefix names its first label", func(t *testing.T) {
		t.Parallel()
		files := map[string]string{".github/ISSUE_TEMPLATE/bug.md": bug}
		out, code := judge(t, files, "The app crashes on launch", "Bug")
		acceptance.Sees(t, out, code, 1, "the Bug label needs a title that starts with [Bug]")
		out, code = judge(t, files, "[Bug] The app crashes on launch", "Bug")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("a template with no prefix adds none", func(t *testing.T) {
		t.Parallel()
		plain := strings.Replace(bug, "title: \"[Bug] Short name\"\n", "", 1)
		out, code := judge(t, map[string]string{".github/ISSUE_TEMPLATE/bug.md": plain}, "The app crashes on launch", "Bug")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
}

func Test0001_4(t *testing.T) {
	t.Parallel()
	t.Run("a listed prefix names its label", func(t *testing.T) {
		t.Parallel()
		files := map[string]string{".fitnessrc.json": `{"issueKindLabel": {"prefixes": {"[Task]": "Plan"}}}` + "\n"}
		for _, title := range []string{"[Task] Short name", "[Plan] Short name"} {
			out, code := judge(t, files, title, "Plan")
			acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		}
		out, code := judge(t, files, "[Task] Short name", "question")
		acceptance.Sees(t, out, code, 1, "this [Task] is never checked. Add the Plan label")
	})
	t.Run("an empty label drops a prefix", func(t *testing.T) {
		t.Parallel()
		files := map[string]string{".fitnessrc.json": `{"issueKindLabel": {"prefixes": {"[ADR]": ""}}}` + "\n"}
		out, code := judge(t, files, "Store notes in SQLite", "ADR")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
}

// judge pipes an issue's title and labels to the check in a repo with
// files, as JSON at its target path.
func judge(t *testing.T, files map[string]string, title string, labels ...string) (string, int) {
	t.Helper()
	repo := acceptance.Example(t, "happyRepo", files)
	body, err := json.Marshal(map[string]any{"title": title, "labels": append([]string{}, labels...)})
	acceptance.MustDo(t, err)
	return acceptance.Piped(t, repo, string(body), nil, "--blob", "-", "--as", ".fitness/targets/issue.json", "--checks=issue-kind-label")
}
