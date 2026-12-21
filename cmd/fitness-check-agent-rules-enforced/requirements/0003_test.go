package requirements

import (
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

// longRow is an old untagged table row, long enough that one new clause is
// under a fifth of its letters.
const longRow = "| 9 | Push small commits signed by the bot account, link the Plan from the pull request body alone, and batch the pushes " +
	"so the review bots wake once. Comment a preview link on each static site change, then wait for the bots to answer. | Action | Each write wakes the bots. |"

// table holds longRow under its header.
const table = "# Agents\n\n| # | Description | Type | Why |\n| --- | --- | --- | --- |\n" + longRow + "\n"

func Test0003_1(t *testing.T) {
	t.Parallel()
	given := map[string]string{"AGENTS.md": agents}
	t.Run("0003.1.1 an edit of one letter in an untagged bullet fails", func(t *testing.T) {
		t.Parallel()
		out, code := staged(t, given, map[string]string{"AGENTS.md": strings.Replace(agents, "in issues", "in issue", 1)}, github)
		acceptance.Sees(t, out, code, 1, `AGENTS.md:4: the rule "- Keep notes in issue." names no check`)
	})
	t.Run("0003.1.1 an edit of one clause in a long untagged row fails until the row names a check", func(t *testing.T) {
		t.Parallel()
		edited := strings.Replace(table, "wait for the bots to answer.", "point the PR at `main` and rebase.", 1)
		rows := map[string]string{"AGENTS.md": table}
		out, code := staged(t, rows, map[string]string{"AGENTS.md": edited}, github)
		acceptance.Sees(t, out, code, 1, "AGENTS.md:5: the rule", "names no check", first)
		tagged := strings.Replace(edited, "rebase.", "rebase. {check: cspell}", 1)
		out, code = staged(t, rows, map[string]string{"AGENTS.md": tagged}, github)
		acceptance.Sees(t, out, code, 0, passed)
	})
	t.Run("0003.1.2 a change of spacing, a moved line and a deleted one pass", func(t *testing.T) {
		t.Parallel()
		old := map[string]string{
			"AGENTS.md":            agents + "- Never use cron. {plan: " + shutPlan + "}\n",
			"skills/ship/SKILL.md": "# Ship\n\n- Sign commits.\n",
		}
		for _, change := range []map[string]string{
			{"AGENTS.md": strings.Replace(old["AGENTS.md"], "- Never push to main.", "-  Never push\n  to main.", 1)},
			{"AGENTS.md": "# Agents\n\n- Keep notes in issues.\n- Never use cron. {plan: " + shutPlan + "}\n- Never push to main.\n"},
			{"AGENTS.md": "# Agents\n", "skills/ship/SKILL.md": old["skills/ship/SKILL.md"] + strings.TrimPrefix(old["AGENTS.md"], "# Agents\n\n")},
			{"AGENTS.md": agents},
		} {
			out, code := staged(t, old, change, nil)
			acceptance.Sees(t, out, code, 0, passed)
		}
		spaced := strings.ReplaceAll(strings.Replace(table, "| --- | --- |", "| ----- | - |", 1), "| Action |", "|   Action   |")
		out, code := staged(t, map[string]string{"AGENTS.md": table}, map[string]string{"AGENTS.md": spaced}, nil)
		acceptance.Sees(t, out, code, 0, passed)
	})
	t.Run("0003.1.3 one moved line accounts for one new line", func(t *testing.T) {
		t.Parallel()
		out, code := staged(t, given, map[string]string{
			"AGENTS.md":            "# Agents\n\n- Never push to main.\n",
			"skills/ship/SKILL.md": "# Ship\n\n- Keep notes in issues.\n- Keep notes in issues.\n",
		}, nil)
		acceptance.Sees(t, out, code, 1, `skills/ship/SKILL.md:4: the rule "- Keep notes in issues." names no check`)
	})
}

func Test0003_2(t *testing.T) {
	t.Parallel()
	t.Run("dropping the tag of a tagged rule fails naming the line", func(t *testing.T) {
		t.Parallel()
		tagged := map[string]string{"AGENTS.md": agents + "- Never misspell a word. {check: cspell}\n"}
		for _, text := range []string{"- Never misspell a word.", "- Never misspell any word."} {
			out, code := staged(t, tagged, withLine(text), github)
			acceptance.Sees(t, out, code, 1, `AGENTS.md:5: the rule "`+text+`" drops the tag it had`)
		}
	})
}
