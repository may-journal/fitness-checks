// Package requirements proves the readme-dedupe check's docs/requirements
// as a user meets them. Each test runs the installer at FITNESS_INSTALL in a
// copied example repo.
package requirements

import (
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

// TestMain keeps the host's git config out of the example repos.
func TestMain(m *testing.M) { acceptance.Main(m) }

// The doc comment the fixtures share, and the package that holds it.
const (
	fact  = "Store keeps each record on disk until the owner deletes it."
	store = "store/store.go"
)

// storeGo is a package whose doc comment states fact on line 1.
const storeGo = "// Package store saves records. " + fact + "\npackage store\n"

// dedupe runs the check on happyRepo with the store package and files
// written over it.
func dedupe(t *testing.T, files map[string]string) (string, int) {
	t.Helper()
	files[store] = storeGo
	return acceptance.Fitness(t, acceptance.Example(t, "happyRepo", files), nil, "readme-dedupe")
}

// rootReadme is a root README whose third line is body.
func rootReadme(body string) string {
	return "# App\n\n" + body + "\n"
}

func Test0001_1(t *testing.T) {
	t.Parallel()
	t.Run("0001.1 a root README that copies a doc comment fails naming both lines", func(t *testing.T) {
		t.Parallel()
		out, code := dedupe(t, map[string]string{"README.md": rootReadme("See [the store](store/store.go). " + fact)})
		acceptance.Sees(t, out, code, 1, "README.md:3: restates store/store.go:1. Next: delete the copy and link to store/store.go.")
	})
}

func Test0001_2(t *testing.T) {
	t.Parallel()
	t.Run("0001.2 a sentence in a nearer README fails on the farther one", func(t *testing.T) {
		t.Parallel()
		const shared = "Records sync to the cloud every night at midnight."
		out, code := dedupe(t, map[string]string{
			"README.md":       rootReadme(shared),
			"store/README.md": "# store\n\n" + shared + "\n",
		})
		acceptance.Sees(t, out, code, 1, "README.md:3: restates store/README.md:3")
		if strings.Contains(out, "store/README.md:3: restates") {
			t.Errorf("the nearer README failed:\n%s", out)
		}
	})
}

func Test0001_3(t *testing.T) {
	t.Parallel()
	t.Run("0001.3 a link or a fenced repeat or a skip with a reason passes", func(t *testing.T) {
		t.Parallel()
		for _, files := range []map[string]string{
			{"README.md": rootReadme("See [the store](store/store.go).")},
			{"README.md": rootReadme("```\n" + fact + "\n```")},
			{
				"README.md":       rootReadme(fact),
				".fitnessrc.json": `{"readmeDedupe": {"skip": [{"path": "README.md", "reason": "frozen launch copy"}]}}`,
			},
		} {
			out, code := dedupe(t, files)
			acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		}
	})
}

func Test0001_4(t *testing.T) {
	t.Parallel()
	t.Run("0001.4 a skip with no reason fails naming the entry", func(t *testing.T) {
		t.Parallel()
		out, code := dedupe(t, map[string]string{
			"README.md":       rootReadme(fact),
			".fitnessrc.json": `{"readmeDedupe": {"skip": [{"path": "README.md"}]}}`,
		})
		acceptance.Sees(t, out, code, 1, "readmeDedupe.skip holds `README.md` with no reason")
	})
}

func Test0001_5(t *testing.T) {
	t.Parallel()
	t.Run("0001.5 a README that copies a requirement doc fails naming its line", func(t *testing.T) {
		t.Parallel()
		const step = "THEN each record stays on disk until the owner deletes it"
		out, code := dedupe(t, map[string]string{
			"README.md":                         rootReadme("Each record stays on disk until the owner deletes it."),
			"docs/requirements/0001-records.md": "# 0001 Records\n\n## Requirements\n\n1. Records stay\n   1. GIVEN Developer saves a record\n      1. WHEN the app restarts\n         1. " + step + "\n",
		})
		acceptance.Sees(t, out, code, 1, "README.md:3: restates docs/requirements/0001-records.md:8")
	})
}
