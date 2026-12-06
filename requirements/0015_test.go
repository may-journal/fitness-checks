package requirements

import (
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

func Test0015_1(t *testing.T) {
	t.Parallel()
	runCases(t, []edgeCase{
		{"an edit to a file a check never reads reaches it nowhere", func(t *testing.T) {
			t.Parallel()
			for check, paths := range unreadEdits {
				if all, err := describedChecks(); err == nil && checkkit.Requiring(checkkit.Effective(all[check]), checkkit.RequiresRepo) {
					t.Errorf("%s requires the repo, so an edit to any file reruns it", check)
				}
				patternReaches(t, check, paths[0], true)
				patternReaches(t, check, paths[1], false)
			}
		}},
	})
}

func Test0015_2(t *testing.T) {
	t.Parallel()
	runCases(t, []edgeCase{
		{"0015.2.1 a Go check starts go only for its settings after a doc edit", func(t *testing.T) {
			t.Parallel()
			for check, sub := range map[string]string{"go-test": "test", "go-vet": "vet"} {
				r := acceptance.NewRerun(t, check, embeddingModule)
				r.Fitness(t)
				acceptance.Write(t, r.Repo, map[string]string{"README.md": "# Example\n\nOne more line.\n"})
				before := r.Calls()
				out, code := r.Fitness(t)
				sees(t, out, code, 0, "All 1 checks passed")
				if started := strings.TrimPrefix(r.Calls(), before); r.Judged(sub) != 1 || !onlySettings(started) {
					t.Errorf("%s started go for more than its settings after a doc edit:\n%s", check, started)
				}
			}
		}},
		{"0015.2.2 a Go check runs go again after an embedded file changes", func(t *testing.T) {
			t.Parallel()
			for check, sub := range map[string]string{"go-test": "test", "go-vet": "vet"} {
				r := acceptance.NewRerun(t, check, embeddingModule)
				r.Fitness(t)
				acceptance.Write(t, r.Repo, map[string]string{"note.txt": "Another note.\n"})
				out, code := r.Fitness(t)
				sees(t, out, code, 0, "All 1 checks passed")
				if r.Judged(sub) != 2 {
					t.Errorf("%s kept its pass after an embedded file changed:\n%s", check, r.Calls())
				}
			}
		}},
	})
}

// embeddingModule is a Go module whose package embeds note.txt.
var embeddingModule = map[string]string{
	"go.mod":    "module m\n\ngo 1.21\n",
	"m.go":      "package m\n\nimport _ \"embed\"\n\n//go:embed note.txt\nvar note string\n",
	"m_test.go": "package m\n\nimport \"testing\"\n\nfunc TestFine(t *testing.T) {}\n",
	"note.txt":  "A note.\n",
}

// unreadEdits holds, for each check that names the files it reads, one
// file it reads and one it never reads.
var unreadEdits = map[string][2]string{
	"go-test":                      {"pkg/testdata/in.json", "README.md"},
	"go-vet":                       {"pkg/run.go", "docs/guide.md"},
	"doc-template":                 {"docs/guide.md", "pkg/run.go"},
	"markdown-filename-camel-case": {"docs/guide.md", "pkg/run.go"},
	"markdown-filename-kebab-case": {"docs/guide.md", "pkg/run.go"},
	"mermaid-level-bleed":          {"docs/architecture/01-system-context.md", "pkg/run.go"},
	"adr-as-issue":                 {"docs/ADR.MD", "pkg/run.go"},
	"toggle-owned-variants":        {"App/View.swift", "README.md"},
	"localized-text":               {"App/Words.xcstrings", "README.md"},
	"repeated-string-literals":     {"web/app.ts", "README.md"},
	"swift-storybook-requirements": {"docs/requirements/0001-home.md", "README.md"},
}
