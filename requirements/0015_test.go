package requirements

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/may-journal/fitness-checks/internal/owned"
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

func Test0015_3(t *testing.T) {
	t.Parallel()
	runCases(t, []edgeCase{
		{"0015.3.1 each Markdown owner names a check folder under cmd", func(t *testing.T) {
			t.Parallel()
			for _, o := range owned.Owners {
				if _, err := os.Stat(filepath.Join("..", "cmd", "fitness-check-"+o.Check)); err != nil {
					t.Errorf("owner %q names no check folder under cmd: %v", o.Check, err)
				}
			}
		}},
		{"0015.3.1 no two Markdown owners name the same page", func(t *testing.T) {
			t.Parallel()
			seen := map[string]bool{}
			for _, o := range owned.Owners {
				if seen[o.Page] {
					t.Errorf("two owners name the page %q", o.Page)
				}
				seen[o.Page] = true
			}
		}},
		{"0015.3.2 agent instructions belong to a catalog check", func(t *testing.T) {
			t.Parallel()
			for f, want := range agentOwners {
				if o, _ := owned.Of(nil, f); o.Check != want {
					t.Errorf("%s is owned by %q, want %s", f, o.Check, want)
				}
			}
		}},
	})
}

// agentOwners maps agent instruction files, in any case, to their owner. A
// copy in a test folder is a fixture, and an extra skill page, such as a runbook, has none.
var agentOwners = map[string]string{
	"AGENTS.md":                     "agent-rules-enforced",
	"pkg/AGENTS.md":                 "agent-rules-enforced",
	"Agents.md":                     "agent-rules-enforced",
	"skills/ship/SKILL.md":          "agent-rules-enforced",
	".cursor/rules/go.mdc":          "agent-rules-enforced",
	"skills/ship/runbooks/page.md":  "",
	"tests/examples/demo/AGENTS.md": "requirements",
}
