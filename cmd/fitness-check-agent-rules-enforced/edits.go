package main

import (
	"cmp"
	"maps"
	"slices"

	"github.com/may-journal/fitness-checks/internal/agents"
	"github.com/may-journal/fitness-runner/go/pkg/gitx"
)

// edit is one kept agent file and the blocks a change adds to it.
type edit struct {
	file  string
	fresh []block
}

// readEdits reads each changed agent file's new blocks, and pools the texts
// every changed agent file or CLAUDE.md lost.
func readEdits(root string, changes, extra []string) ([]edit, lost) {
	base := gitx.ScopeBase(root)
	renamed := gitx.Renames(root, base)
	sources := slices.Collect(maps.Values(renamed))
	var gone lost
	var edits []edit
	for _, f := range slices.DeleteFunc(slices.Clone(changes), func(f string) bool { return slices.Contains(sources, f) }) {
		now, kept := rulesNow(root, f, extra)
		fresh, left := changedBlocks(rulesAt(root, base, cmp.Or(renamed[f], f), extra), now)
		gone = append(gone, left...)
		if kept {
			edits = append(edits, edit{f, fresh})
		}
	}
	return edits, gone
}

// rulesNow is agent file f as the run judges it, and whether the change
// keeps it. Any other file holds no rules.
func rulesNow(root, f string, extra []string) (string, bool) {
	if !agents.Is(f, extra...) {
		return "", false
	}
	return gitx.Judged(root, f)
}

// rulesAt is agent file or CLAUDE.md f at commit base. Any other file held no
// rules, so one renamed into agent Markdown is new in full.
func rulesAt(root, base, f string, extra []string) string {
	if !agents.Is(f, extra...) && !isClaude(f) {
		return ""
	}
	return gitx.FileAt(root, base, f)
}
