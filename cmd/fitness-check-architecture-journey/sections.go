package main

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/may-journal/fitness-checks/internal/packages"
	"github.com/may-journal/fitness-runner/go/pkg/gitx"
)

const (
	sectionMarker = "## "
	sectionFix    = "extend an existing flow with the requirement's numbered nodes and callout rows, and cite the requirement there"
)

// journeyDocs keeps the journey docs among files, which the package root dir holds.
func journeyDocs(dir string, files []string) []string {
	var docs []string
	for _, file := range files {
		if isJourneyDoc(packages.Rel(dir, file)) {
			docs = append(docs, file)
		}
	}
	return docs
}

// replayHeads are the refs git keeps while a commit replays another one, as gitx.Replaying names them.
var replayHeads = []string{"MERGE_HEAD", "CHERRY_PICK_HEAD", "REVERT_HEAD"}

// baseDocs reads each of docs as its base holds it, leaving out a doc the base lacks.
// One git call answers for the whole run, and a commit that replays changes reads none.
func baseDocs(root string, docs []string) map[string]string {
	if len(docs) == 0 {
		return nil
	}
	base, replays := scope(root)
	if base == "" {
		return nil
	}
	objects := make([]string, len(docs))
	for i, doc := range docs {
		objects[i] = base + ":" + doc
	}
	held, _ := gitx.ShowAll(root, slices.Concat(objects, replays))
	if holdsAny(held, replays) {
		return nil
	}
	return byDoc(held, objects, docs)
}

// holdsAny reports whether git held any of refs.
func holdsAny(held map[string]string, refs []string) bool {
	return slices.ContainsFunc(refs, func(ref string) bool {
		_, ok := held[ref]
		return ok
	})
}

// byDoc keys each object git held by the doc it is, objects and docs being in one order.
func byDoc(held map[string]string, objects, docs []string) map[string]string {
	before := map[string]string{}
	for i, object := range objects {
		if body, ok := held[object]; ok {
			before[docs[i]] = body
		}
	}
	return before
}

// scope names the base the docs are compared against and the refs that mark a replayed commit, as gitx.ScopeBase and gitx.Replaying decide them.
// The base is a pull request's merge base or else the last commit, an amended commit's parent, and a pull request replays nothing.
func scope(root string) (base string, replays []string) {
	switch {
	case os.Getenv("GITHUB_BASE_REF") != "":
		return gitx.ScopeBase(root), nil
	case gitx.Amending():
		return "HEAD^", append(slices.Clone(replayHeads), "HEAD^2")
	default:
		return "HEAD", replayHeads
	}
}

// isJourneyDoc reports whether rel, inside a package root, is its journey view.
func isJourneyDoc(rel string) bool {
	folder := path.Dir(rel)
	return (folder == "architecture" || folder == "docs/architecture") && path.Base(rel) == "05-user-journey.md"
}

// docSections fails each `##` section the journey doc file holds that its base lacks.
// A doc new in the change, which before lacks, keeps its sections.
func docSections(root string, before map[string]string, file string) []string {
	old, existed := before[file]
	body, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(file)))
	if !existed || err != nil {
		return nil
	}
	return newSections(file, old, string(body))
}

// newSections names each section of body that before lacks, at its line.
// Two sections of one title count against the copies before holds.
func newSections(file, before, body string) []string {
	had := map[string]int{}
	for _, s := range sections(before) {
		had[s.title]++
	}
	var errs []string
	for _, s := range sections(body) {
		if had[s.title] > 0 {
			had[s.title]--
			continue
		}
		errs = append(errs, fmt.Sprintf("%s:%d: the journey doc gains the new section `%s%s`; %s", file, s.line, sectionMarker, s.title, sectionFix))
	}
	return errs
}

// section is one `##` heading of a doc and its line.
type section struct {
	title string
	line  int
}

// sections lists the `##` headings of text outside code fences.
func sections(text string) []section {
	var out []section
	fenced := false
	for i, line := range strings.Split(text, "\n") {
		if isFence(line) {
			fenced = !fenced
		} else if title, ok := strings.CutPrefix(line, sectionMarker); ok && !fenced {
			out = append(out, section{strings.TrimSpace(title), i + 1})
		}
	}
	return out
}

// isFence reports a line that opens or closes a code fence.
func isFence(line string) bool {
	trimmed := strings.TrimSpace(line)
	return strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~")
}
