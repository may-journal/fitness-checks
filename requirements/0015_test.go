package requirements

import (
	"testing"

	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

func Test0015_1(t *testing.T) {
	t.Parallel()
	runCases(t, []edgeCase{
		{"an edit to a file a check never reads reaches it nowhere", func(t *testing.T) {
			t.Parallel()
			for check, paths := range unreadEdits {
				t.Run(check, func(t *testing.T) {
					t.Parallel()
					if all, err := describedChecks(); err == nil && checkkit.Requiring(checkkit.Effective(all[check]), checkkit.RequiresRepo) {
						t.Errorf("%s requires the repo, so an edit to any file reruns it", check)
					}
					patternReaches(t, check, paths[0], true)
					patternReaches(t, check, paths[1], false)
				})
			}
		}},
	})
}

// unreadEdits holds, for each check that names the files it reads, one
// file it reads and one it never reads.
var unreadEdits = map[string][2]string{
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
