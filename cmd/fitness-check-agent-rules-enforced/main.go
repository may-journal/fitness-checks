package main

import (
	"context"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/may-journal/fitness-checks/internal/agents"
	"github.com/may-journal/fitness-checks/internal/config"
	"github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
	"github.com/may-journal/fitness-runner/go/pkg/gitx"
	"github.com/may-journal/fitness-runner/go/pkg/walkfs"
)

func main() {
	program.Configured(docSource, config.Keys(defaults, configSource), checkkit.Check{
		Describe: checkkit.Describe{
			Name:     "agent-rules-enforced",
			Scope:    checkkit.ScopeFiles,
			Requires: []checkkit.Requirement{checkkit.RequiresRepo, checkkit.RequiresGitHub},
		},
		Run: run,
	})
}

// askBudget bounds every GitHub read in a run, inside the check's timeout,
// so a stalled network ends in a note.
const askBudget = 20 * time.Second

// quoteRunes is how much of a rule a finding quotes.
const quoteRunes = 60

// run fails a change to agent instructions that adds or edits a rule no
// fitness check enforces. A rule in prose alone drifts, so the check comes
// first and each rule line names it
// (https://github.com/may-journal/fitness-checks/issues/392).
func run(root string, _ []string) (checkkit.Result, error) {
	if gitx.Replaying(root) {
		return checkkit.Pass(0), nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), askBudget)
	defer cancel()
	j := &judge{gh: newGitHub(ctx, root)}
	extra := extraGlobs(root)
	var files int
	if changes := gitx.CommitChanges(root); changes == nil {
		files = j.scanAll(root, extra)
	} else {
		j.noClaude(slices.DeleteFunc(slices.Clone(changes), func(f string) bool { return !present(root, f) }))
		files = j.scanDiff(root, changes, extra)
	}
	return j.result(files), nil
}

// judge gathers the findings and the notes of one run.
type judge struct {
	gh    *github
	errs  []string
	notes []string
	// noted is set once the unverified note is added.
	noted bool
}

// scanAll judges every check tag in agent Markdown and returns the files
// read. It leaves out plan tags, so closing a Plan never turns main red.
func (j *judge) scanAll(root string, extra []string) int {
	all, err := walkfs.AllFiles(root)
	if err != nil {
		j.notes = append(j.notes, "cannot list the repo's files: "+err.Error())
		return 0
	}
	j.noClaude(all)
	files := 0
	for _, f := range slices.DeleteFunc(all, func(f string) bool { return !judged(root, f, extra) }) {
		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f)))
		if err != nil {
			j.notes = append(j.notes, walkfs.Unreadable(f, err))
			continue
		}
		files++
		for _, b := range blocksOf(string(raw)) {
			j.checks(f, b)
		}
	}
	return files
}

// claudeName is the file Claude Code reads, which the repo replaces with
// AGENTS.md so every agent reads one copy of the rules.
const claudeName = "CLAUDE.md"

// noClaude fails each CLAUDE.md among files, a file or a symlink, at any
// depth.
func (j *judge) noClaude(files []string) {
	for _, f := range files {
		if isClaude(f) {
			j.errs = append(j.errs, f+": a CLAUDE.md file or symlink; agent instructions live in AGENTS.md alone, so every agent reads one copy. Next: move its content into AGENTS.md, then delete "+f+".")
		}
	}
}

// isClaude reports whether f is a CLAUDE.md, in any case.
func isClaude(f string) bool {
	return strings.EqualFold(path.Base(f), claudeName)
}

// present reports whether the run judges f as kept, not deleted.
func present(root, f string) bool {
	_, ok := gitx.Judged(root, f)
	return ok
}

// judged reports whether a full scan reads f: agent Markdown that is no
// symlink. A link such as pkg/AGENTS.md to AGENTS.md holds no text of its own.
func judged(root, f string, extra []string) bool {
	info, err := os.Lstat(filepath.Join(root, filepath.FromSlash(f)))
	return agents.Is(f, extra...) && err == nil && info.Mode()&os.ModeSymlink == 0
}

// scanDiff judges the blocks a change adds to agent Markdown and returns the
// files judged, so a deleted line passes. A line may move from any changed
// agent file.
func (j *judge) scanDiff(root string, changes, extra []string) int {
	edits, gone := readEdits(root, changes, extra)
	for i, e := range edits {
		edits[i].fresh = slices.DeleteFunc(e.fresh, func(b block) bool {
			return gone.claim(func(old string) bool { return unchanged(old, b.text) })
		})
	}
	for _, e := range edits {
		for _, b := range e.fresh {
			j.changed(e.file, b, &gone)
		}
	}
	return len(edits)
}

// changed judges one added or edited block. A tag names a check that exists,
// and a block with no tag passes only when it states no rule and lost none.
func (j *judge) changed(file string, b block, gone *lost) {
	switch {
	case len(tagsOf(b.text)) > 0:
		j.planned(file, b)
		j.checks(file, b)
	case gone.claim(func(old string) bool { return len(tagsOf(old)) > 0 && similar(old, b.text) }):
		j.fail(file, b, fmt.Sprintf("the rule %q drops the tag it had", quote(b.text)),
			"name the check that enforces it with {check: <name>}, or delete the rule with the check")
	case isRule(b):
		j.fail(file, b, fmt.Sprintf("the rule %q names no check", quote(b.text)),
			"build the check that enforces it first, then end the line with {check: <name>}")
	}
}

// planned fails each plan tag of an added or edited block, since a Plan
// promises a check and enforces nothing.
func (j *judge) planned(file string, b block) {
	for _, t := range tagsOf(b.text) {
		if t.kind == "plan" {
			j.fail(file, b, t.String()+" names a Plan, which enforces nothing yet",
				"build the check first, then add the rule with {check: <name>}")
		}
	}
}

// checks fails each check tag that names no registered check.
func (j *judge) checks(file string, b block) {
	for _, t := range tagsOf(b.text) {
		if t.kind != "check" {
			continue
		}
		ok, err := j.gh.registered(t.value)
		switch {
		case err != nil:
			j.unverified(err)
		case !ok:
			j.fail(file, b, t.String()+" names no registered check",
				"name a check in the fitness-check index, or build the check first")
		}
	}
}

// fail records a finding at file and the block's line, why it fails and the
// next step.
func (j *judge) fail(file string, b block, why, next string) {
	j.errs = append(j.errs, fmt.Sprintf("%s:%d: %s. Next: %s.", file, b.n, why, next))
}

// unverified notes, once, that GitHub could not answer for some tags. A tag
// the check could not see never fails.
func (j *judge) unverified(err error) {
	if !j.noted {
		j.noted = true
		j.notes = append(j.notes, "some tags were not verified: "+err.Error())
	}
}

// result fails on any finding and carries the notes either way.
func (j *judge) result(files int) checkkit.Result {
	r := checkkit.Pass(files)
	if len(j.errs) > 0 {
		r = checkkit.Fail(files, j.errs...)
	}
	r.Info = j.notes
	return r
}

// quote is the start of a rule, short enough to read in a finding.
func quote(text string) string {
	runes := []rune(stripTags(text))
	if len(runes) <= quoteRunes {
		return string(runes)
	}
	return string(runes[:quoteRunes]) + "…"
}
