// Package requirements proves the readme-dedupe check's docs/requirements
// as a user meets them. Each test runs the installer at FITNESS_INSTALL in a
// copied example repo.
package requirements

import (
	"os"
	"path/filepath"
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

// lean is a README that holds only what the check allows.
const lean = "# App\n\nSaves records.\n\n- [Store](store/store.go)\n- [`fitness explain app`](https://example.com) lists its keys\n\n" +
	"## Behavior\n\n[Requirements](docs/requirements)\n\n## Example\n\n```\nfitness app\n```\n"

// dedupe runs the check, with args, on happyRepo with the store package and
// files written over it.
func dedupe(t *testing.T, files map[string]string, args ...string) (string, int, string) {
	t.Helper()
	files[store] = storeGo
	repo := acceptance.Example(t, "happyRepo", files)
	out, code := acceptance.Fitness(t, repo, nil, append([]string{"readme-dedupe"}, args...)...)
	return out, code, repo
}

// rootReadme is a root README whose summary, on line 3, is summary.
func rootReadme(summary string) string {
	return "# App\n\n" + summary + "\n"
}

func Test0001_3(t *testing.T) {
	t.Parallel()
	t.Run("0001.3 a README of links passes", func(t *testing.T) {
		t.Parallel()
		out, code, _ := dedupe(t, map[string]string{"README.md": lean})
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
	t.Run("0001.3 front matter and HTML comments pass unseen", func(t *testing.T) {
		t.Parallel()
		out, code, _ := dedupe(t, map[string]string{"README.md": "---\ntitle: App\n---\n\n<!-- cspell:ignore App -->\n" + lean})
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	})
}

func Test0001_6(t *testing.T) {
	t.Parallel()
	t.Run("0001.6.1 a paragraph or a table fails naming each line", func(t *testing.T) {
		t.Parallel()
		out, code, _ := dedupe(t, map[string]string{"README.md": lean + "\nIt saves fast.\n\n| a | b |\n"})
		acceptance.Sees(t, out, code, 1, "README.md:18: holds text that is no title, summary or link", "README.md:20: holds text", "move it into the Go doc comment on the code it describes")
	})
	t.Run("0001.6.2 a heading no section names fails naming its line", func(t *testing.T) {
		t.Parallel()
		out, code, _ := dedupe(t, map[string]string{"README.md": lean + "\n## Notes\n"})
		acceptance.Sees(t, out, code, 1, "README.md:18: holds a heading no check needs", "move it into the Go doc comment on the code it describes")
	})
	t.Run("0001.6.3 a code block outside a named section fails naming its fence", func(t *testing.T) {
		t.Parallel()
		out, code, _ := dedupe(t, map[string]string{"README.md": rootReadme("Saves records.") + "\n```\nmake\n```\n"})
		acceptance.Sees(t, out, code, 1, "README.md:5: holds a code block outside the sections a check keeps")
	})
}

func Test0001_7(t *testing.T) {
	t.Parallel()
	t.Run("0001.7 a summary of two sentences fails naming its line", func(t *testing.T) {
		t.Parallel()
		out, code, _ := dedupe(t, map[string]string{"README.md": rootReadme("Saves records. It is fast.")})
		acceptance.Sees(t, out, code, 1, "README.md:3: runs the summary past one sentence")
	})
}

func Test0001_4(t *testing.T) {
	t.Parallel()
	t.Run("0001.4 a config that sets skip fails naming the key", func(t *testing.T) {
		t.Parallel()
		out, code, _ := dedupe(t, map[string]string{
			"README.md":       lean,
			".fitnessrc.json": `{"readmeDedupe": {"skip": []}}`,
		})
		acceptance.Sees(t, out, code, 1, "readmeDedupe.skip is not an option, because no README may skip the check")
	})
}

func Test0001_8(t *testing.T) {
	t.Parallel()
	t.Run("0001.8 the fix trims a README to its links", func(t *testing.T) {
		t.Parallel()
		out, code, repo := dedupe(t, map[string]string{
			"README.md": "# App\n\nSaves records. It is fast.\nMore words.\n\n- [Store](store/store.go)\n\n## Usage\n\nRun it.\n",
		}, "--fix")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		got, err := os.ReadFile(filepath.Join(repo, "README.md"))
		acceptance.MustDo(t, err)
		if want := "# App\n\nSaves records.\n\n- [Store](store/store.go)\n"; string(got) != want {
			t.Errorf("--fix left\n%s\nwant\n%s", got, want)
		}
	})
	t.Run("0001.8 the fix keeps a lone URL line", func(t *testing.T) {
		t.Parallel()
		readme := "# App\n\nSaves records.\n\nhttps://github.com/acme/app/issues/5\n\n- <https://github.com/acme/app/issues/6>\n\nSee https://example.com for more.\n"
		out, code, repo := dedupe(t, map[string]string{"README.md": readme}, "--fix")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		got, err := os.ReadFile(filepath.Join(repo, "README.md"))
		acceptance.MustDo(t, err)
		if want := "# App\n\nSaves records.\n\nhttps://github.com/acme/app/issues/5\n\n- <https://github.com/acme/app/issues/6>\n"; string(got) != want {
			t.Errorf("--fix left\n%s\nwant\n%s", got, want)
		}
	})
	for _, c := range []struct{ name, summary, first string }{
		{"plain", "Saves records on the phone, in the cloud and in the\nbackup the user picks. It is fast.\nMore words.\n", "Saves records on the phone, in the cloud and in the backup the user picks."},
		{"quoted", "> Saves records on the phone, in the cloud and in the\n> backup the user picks. It is fast.\n> More words.\n", "> Saves records on the phone, in the cloud and in the backup the user picks."},
		{"link-ended", "Saves records through\n[the store](store/store.go). It is fast.\n", "Saves records through [the store](store/store.go)."},
	} {
		t.Run("0001.8 the fix keeps a wrapped "+c.name+" summary's whole first sentence", func(t *testing.T) {
			t.Parallel()
			out, code, repo := dedupe(t, map[string]string{"README.md": "# App\n\n" + c.summary + "\n- [Store](store/store.go)\n"}, "--fix")
			acceptance.Sees(t, out, code, 0, "All 1 checks passed")
			got, err := os.ReadFile(filepath.Join(repo, "README.md"))
			acceptance.MustDo(t, err)
			if want := "# App\n\n" + c.first + "\n\n- [Store](store/store.go)\n"; string(got) != want {
				t.Errorf("--fix left\n%s\nwant\n%s", got, want)
			}
		})
	}
}

func Test0001_1(t *testing.T) {
	t.Parallel()
	t.Run("0001.1 a summary that copies a doc comment fails naming its line", func(t *testing.T) {
		t.Parallel()
		out, code, _ := dedupe(t, map[string]string{"README.md": rootReadme(fact)})
		acceptance.Sees(t, out, code, 1, "README.md:3: restates store/store.go:1. Next: delete the copy and link to store/store.go.")
		acceptance.AnnotatedAt(t, "readme-dedupe", map[string]string{"README.md": rootReadme(fact), store: storeGo}, "file=README.md,line=3")
	})
}

func Test0001_5(t *testing.T) {
	t.Parallel()
	t.Run("0001.5 a summary that copies a requirement doc fails naming its line", func(t *testing.T) {
		t.Parallel()
		out, code, _ := dedupe(t, map[string]string{
			"README.md":                         rootReadme("Each record stays on disk until the owner deletes it."),
			"docs/requirements/0001-records.md": "# 0001 Records\n\n## Requirements\n\n1. Records stay\n   1. GIVEN Developer saves a record\n      1. WHEN the app restarts\n         1. THEN each record stays on disk until the owner deletes it\n",
		})
		acceptance.Sees(t, out, code, 1, "README.md:3: restates docs/requirements/0001-records.md:8")
	})
}

func Test0001_2(t *testing.T) {
	t.Parallel()
	t.Run("0001.2 a summary a nearer README states fails on the root README", func(t *testing.T) {
		t.Parallel()
		const shared = "Records sync to the cloud every night at midnight."
		out, code, _ := dedupe(t, map[string]string{"README.md": rootReadme(shared), "store/README.md": "# store\n\n" + shared + "\n"})
		acceptance.Sees(t, out, code, 1, "README.md:3: restates store/README.md:3")
		if strings.Contains(out, "store/README.md:3: restates") {
			t.Errorf("the nearer README failed:\n%s", out)
		}
	})
}
