package main

import (
	"cmp"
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

// run fails a change to agent instructions that adds a rule no fitness check
// enforces. A rule in prose alone drifts, so each rule line names the check
// that enforces it, or the open Plan that adds one
// (https://github.com/may-journal/fitness-checks/issues/289).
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

// scanAll judges every tag in every agent Markdown file, so a Plan that
// closed without its check fails a full scan. It returns the files read.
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
		for _, l := range proseLines(string(raw)) {
			j.tags(f, l)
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

// edit is one kept agent file and the lines a change adds to it.
type edit struct {
	file  string
	fresh []line
}

// scanDiff judges the lines a change adds to agent Markdown and returns the
// files judged, so a deleted line passes. A line may reword one that any
// changed agent file lost.
func (j *judge) scanDiff(root string, changes, extra []string) int {
	edits, gone := readEdits(root, changes, extra)
	for _, e := range edits {
		for _, l := range e.fresh {
			j.changed(e.file, l, gone)
		}
	}
	return len(edits)
}

// readEdits reads each changed agent file's new lines, and pools the
// lines every changed agent file or CLAUDE.md lost.
func readEdits(root string, changes, extra []string) ([]edit, map[string]int) {
	base := gitx.ScopeBase(root)
	renamed := gitx.Renames(root, base)
	gone := map[string]int{}
	var edits []edit
	for _, f := range slices.DeleteFunc(slices.Clone(changes), func(f string) bool { return !agents.Is(f, extra...) && !isClaude(f) }) {
		now, kept := gitx.Judged(root, f)
		fresh, lost := changedLines(gitx.FileAt(root, base, cmp.Or(renamed[f], f)), now)
		for text, n := range lost {
			gone[text] += n
		}
		if kept && agents.Is(f, extra...) {
			edits = append(edits, edit{f, fresh})
		}
	}
	return edits, gone
}

// changed judges one added or changed line. Each tag names a registered
// check or an open Plan, and an untagged line passes as untagged judges.
func (j *judge) changed(file string, l line, gone map[string]int) {
	if len(tagsOf(l.text)) > 0 {
		j.tags(file, l)
		return
	}
	j.untagged(file, l, gone)
}

// untagged fails a new rule with no tag, and a reworded rule that dropped
// the tag it had.
func (j *judge) untagged(file string, l line, gone map[string]int) {
	old, reworded := rewordOf(l.text, gone)
	switch {
	case reworded && len(tagsOf(old)) > 0:
		j.fail(file, l, fmt.Sprintf("the rule %q drops the tag it had", quote(l.text)),
			"keep its {check: <name>} or {plan: <URL>} tag, or delete the rule with the check")
	case !reworded && isRule(l.text):
		j.fail(file, l, fmt.Sprintf("the rule %q names no check", quote(l.text)),
			"end the line with {check: <name>} naming the check that enforces it, or {plan: <URL>} linking the open Plan that will add one")
	}
}

// tags judges each tag on a line.
func (j *judge) tags(file string, l line) {
	for _, t := range tagsOf(l.text) {
		if t.kind == "check" {
			j.check(file, l, t)
		} else {
			j.plan(file, l, t)
		}
	}
}

// check fails a tag that names no registered check.
func (j *judge) check(file string, l line, t tag) {
	ok, err := j.gh.registered(t.value)
	switch {
	case err != nil:
		j.unverified(err)
	case !ok:
		j.fail(file, l, t.String()+" names no registered check",
			"name a check in the fitness-check index, or link the open Plan that will add it with {plan: <URL>}")
	}
}

// plan fails a tag whose Plan is closed, missing or no issue URL.
func (j *judge) plan(file string, l line, t tag) {
	if !planURL.MatchString(t.value) {
		j.fail(file, l, t.String()+" is no GitHub issue URL", "link the open Plan as https://github.com/<owner>/<repo>/issues/<number>")
		return
	}
	state, err := j.gh.plan(t.value)
	switch {
	case err != nil:
		j.unverified(err)
	case state == planClosed:
		j.fail(file, l, t.String()+" links a closed Plan", "replace it with {check: <name>} for the check the Plan added, or link an open Plan")
	case state == planMissing:
		j.fail(file, l, t.String()+" links no Plan GitHub can find", "link the open Plan that will add the check")
	}
}

// fail records a finding at file and line, why it fails and the next step.
func (j *judge) fail(file string, l line, why, next string) {
	j.errs = append(j.errs, fmt.Sprintf("%s:%d: %s. Next: %s.", file, l.n, why, next))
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
