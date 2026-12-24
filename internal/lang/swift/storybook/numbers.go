package storybook

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/may-journal/fitness-checks/internal/packages"
	"github.com/may-journal/fitness-checks/internal/requirement"
	"github.com/may-journal/fitness-runner/go/pkg/comments"
	"github.com/may-journal/fitness-runner/go/pkg/gitx"
)

// noBase is the note a pull request passes with when git names no commit to
// compare it with.
const noBase = "WHEN numbers were not compared with the base branch, since git found no commit both share"

// section is a nested page or a branch: the code that shows one WHEN.
type section struct {
	page
	what string
	id   string
}

// sections lists the code that shows each WHEN. The code leaves out the ID, so
// the same section reads alike under any number.
func (d declared) sections() []section {
	var out []section
	for _, p := range d.pages {
		out = append(out, sectionOf(p, fmt.Sprintf("page %q", p.name))...)
	}
	for _, b := range d.branches {
		out = append(out, sectionOf(b.page, b.what)...)
	}
	return out
}

// sectionOf is the section p is, or none when its name starts with no WHEN.
func sectionOf(p page, what string) []section {
	if p.kind != literal || parentID(p.name) == "" {
		return nil
	}
	id := shownID(p.name)
	p.body = strings.ReplaceAll(p.body, id, "")
	return []section{{page: p, what: what, id: id}}
}

// move is a WHEN number that the docs gave to another WHEN.
type move struct {
	// was and is are the words of the WHEN at the number before and now.
	was, is string
	// to is the number the old WHEN has now, and from the one the new WHEN
	// had before. Each is "" for a WHEN only one side has.
	to, from string
}

// staleNumbers returns a finding for each nested page or branch that stays the
// same while its number went to another WHEN. It notes a
// base it cannot find, and asks git nothing when no section names a WHEN.
func staleNumbers(root string, roots, docs []string, read declared) (findings, notes []string) {
	now := read.sections()
	if len(now) == 0 {
		return nil, nil
	}
	base := gitx.ScopeBase(root)
	if base == "" {
		return nil, missingBase()
	}
	b := baseFiles{root: root, rev: base, renames: gitx.Renames(root, base)}
	moves, err := b.moves(roots, docs)
	if err != nil || len(moves) == 0 {
		return nil, unread(err)
	}
	before, err := b.sections(now)
	return stale(roots, moves, before, now), unread(err)
}

// missingBase is noBase in a pull request, and no note for a first commit.
func missingBase() []string {
	if os.Getenv("GITHUB_BASE_REF") == "" {
		return nil
	}
	return []string{noBase}
}

// unread is the note for a git that could not answer, or none.
func unread(err error) []string {
	if err == nil {
		return nil
	}
	return []string{"WHEN numbers were not compared with their base: " + err.Error()}
}

// baseFiles reads files as commit rev holds them.
type baseFiles struct {
	root, rev string
	renames   map[string]string
}

// read returns each of files as the base holds it, by its path now. A file
// the base lacks is left out.
func (b baseFiles) read(files []string) (map[string]string, error) {
	var objects []string
	for _, f := range files {
		objects = append(objects, b.object(f))
	}
	held, err := gitx.ShowAll(b.root, objects)
	out := map[string]string{}
	for _, f := range files {
		if body, ok := held[b.object(f)]; ok {
			out[f] = body
		}
	}
	return out, err
}

// object names file at the base, by its path there.
func (b baseFiles) object(file string) string {
	return b.rev + ":" + cmp.Or(b.renames[file], file)
}

// moves maps each WHEN number that went to another WHEN, keyed by package
// root and ID.
func (b baseFiles) moves(roots, docs []string) (map[string]move, error) {
	bodies, err := b.read(docs)
	limit := requirement.MaxSteps(b.root)
	loaded, _, _ := requirement.LoadWith(b.root, docs, limit)
	out := map[string]move{}
	for _, d := range loaded {
		old, _ := requirement.ParseWith(d.Path, bodies[d.Path], limit)
		for _, a := range d.Acceptances {
			addMoves(out, packages.Of(roots, d.Path), whensOf([]requirement.Document{old}, a.ID), a.Whens)
		}
	}
	return out, err
}

// addMoves adds each number of one acceptance whose WHEN before is another
// WHEN now, when either has a number on the other side. A WHEN only reworded
// keeps its number.
func addMoves(out map[string]move, pkg string, before, now []requirement.Step) {
	for i := range min(len(before), len(now)) {
		m := move{was: before[i].When, is: now[i].When}
		m.to, m.from = numberOf(now, m.was), numberOf(before, m.is)
		if m.was != m.is && m.to+m.from != "" {
			out[key(pkg, now[i].ID)] = m
		}
	}
}

// numberOf is the ID of the WHEN with these words, or "".
func numberOf(whens []requirement.Step, words string) string {
	for _, w := range whens {
		if w.When == words {
			return w.ID
		}
	}
	return ""
}

// key names ID id in package root pkg.
func key(pkg, id string) string {
	return pkg + " " + id
}

// sections reads the sections that the files of now held at the base.
func (b baseFiles) sections(now []section) ([]section, error) {
	var files []string
	for _, s := range now {
		if !slices.Contains(files, s.file) {
			files = append(files, s.file)
		}
	}
	bodies, err := b.read(files)
	var out []section
	for _, f := range files {
		read, _ := fileDeclares(f, string(comments.CodeView(f, []byte(bodies[f]))))
		out = append(out, read.sections()...)
	}
	return out, err
}

// stale returns a finding for each section of now that shows, unchanged,
// the WHEN its number had before.
func stale(roots []string, moves map[string]move, before, now []section) []string {
	old, current := codeByID(roots, before), codeByID(roots, now)
	var out []string
	for _, s := range now {
		pkg := packages.Of(roots, s.file)
		m, moved := moves[key(pkg, s.id)]
		stays := moved && old[key(pkg, s.id)][s.body]
		if stays && !m.fits(s, pkg, old, current) {
			out = append(out, s.at()+" - "+m.finding(s))
		}
	}
	return out
}

// fits reports whether section s, unchanged, still shows the right WHEN. Its
// code is then the new WHEN's own, or a copy of what the old WHEN took to its
// new number.
func (m move) fits(s section, pkg string, old, current map[string]map[string]bool) bool {
	return old[key(pkg, m.from)][s.body] || current[key(pkg, m.to)][s.body]
}

// codeByID is the set of section code for each package root and ID.
func codeByID(roots []string, sections []section) map[string]map[string]bool {
	out := map[string]map[string]bool{}
	for _, s := range sections {
		k := key(packages.Of(roots, s.file), s.id)
		if out[k] == nil {
			out[k] = map[string]bool{}
		}
		out[k][s.body] = true
	}
	return out
}

// finding says which WHEN section s still shows, and what to do.
func (m move) finding(s section) string {
	if m.to != "" {
		return fmt.Sprintf("%s still shows WHEN %q, which is now %s; give it that ID, since %s is now %q", s.what, m.was, m.to, s.id, m.is)
	}
	return fmt.Sprintf("%s still shows WHEN %q, which the doc dropped; %s is now %q, which was %s, so show that", s.what, m.was, s.id, m.is, m.from)
}
