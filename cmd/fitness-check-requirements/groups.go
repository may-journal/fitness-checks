package main

import (
	"fmt"
	"strings"

	"github.com/may-journal/fitness-checks/internal/requirement"
)

// groups holds what the group rules need to know about the docs.
type groups struct {
	headings  map[string]string
	byHeading map[string]string
	defined   map[string]bool
	declared  map[string]string
	reported  map[string]bool
}

// groupErrors fails a Vitest or Jest test outside the one describe that is
// titled with its doc's heading. Ownership errors cover every other test.
func groupErrors(docs []requirement.Document, tests []reqTest) []string {
	g := newGroups(docs)
	var errs []string
	for _, t := range tests {
		if g.judges(t) {
			errs = append(errs, g.once(g.test(t))...)
		}
	}
	return errs
}

// newGroups indexes each doc's heading and acceptances.
func newGroups(docs []requirement.Document) *groups {
	g := &groups{headings: map[string]string{}, byHeading: map[string]string{}, defined: map[string]bool{}, declared: map[string]string{}, reported: map[string]bool{}}
	for _, d := range docs {
		g.index(d)
	}
	return g
}

// index records one doc.
func (g *groups) index(d requirement.Document) {
	if d.Title != "" {
		g.headings[d.ID] = d.ID + " " + d.Title
		g.byHeading[d.ID+" "+d.Title] = d.ID
	}
	for _, a := range d.Acceptances {
		g.defined[a.ID] = true
	}
}

// judges reports whether t is in a grouped language and owns a defined acceptance.
func (g *groups) judges(t reqTest) bool {
	return t.module.Tests.Grouped && g.defined[t.ID]
}

// once drops an error already reported, so a group serves every test it holds.
func (g *groups) once(errs []string) []string {
	var fresh []string
	for _, e := range errs {
		if !g.reported[e] {
			g.reported[e] = true
			fresh = append(fresh, e)
		}
	}
	return fresh
}

// expected is the describe to write for t.
func (g *groups) expected(t reqTest) string {
	if h := g.headings[t.ID[:4]]; h != "" {
		return fmt.Sprintf("describe('%s')", h)
	}
	return "describe('NNNN <doc title>')"
}

// test judges one test's groups against its doc's heading.
func (g *groups) test(t reqTest) []string {
	switch {
	case t.Table:
		return []string{fmt.Sprintf("%s: %s is a table test, so its rows repeat %s; write one test for the acceptance", t.Loc, t.Name, t.ID)}
	case len(t.Groups) == 0:
		return []string{fmt.Sprintf("%s: %s sits outside any describe; put it in %s", t.Loc, t.Name, g.expected(t))}
	case len(t.Groups) > 1:
		return []string{fmt.Sprintf("%s: %s sits in nested groups (%s); keep it in the one %s", t.Loc, t.Name, groupTitles(t), g.expected(t))}
	}
	return g.title(t, t.Groups[0].Title, t.Groups[0].Loc, t.Groups[0].Table)
}

// title judges the one describe around t.
func (g *groups) title(t reqTest, title, loc string, table bool) []string {
	doc, known := g.byHeading[title]
	switch {
	case table:
		return []string{fmt.Sprintf("%s: the describe holding %s is a table; write %s", loc, t.Name, g.expected(t))}
	case !known:
		return []string{fmt.Sprintf("%s: describe(%q) is no doc's heading; title it %s", loc, title, g.expected(t))}
	case doc != t.ID[:4]:
		return []string{fmt.Sprintf("%s: %s sits in describe(%q), which is doc %s; move it to %s", t.Loc, t.Name, title, doc, g.expected(t))}
	}
	return g.repeat(title, loc)
}

// repeat fails a second describe that repeats a doc's heading.
func (g *groups) repeat(title, loc string) []string {
	first, seen := g.declared[title]
	if !seen {
		g.declared[title] = loc
		return nil
	}
	if first == loc {
		return nil
	}
	return []string{fmt.Sprintf("%s: a second describe(%q), after %s; keep one describe per doc", loc, title, first)}
}

// groupTitles lists a test's group titles, outermost first.
func groupTitles(t reqTest) string {
	titles := make([]string, 0, len(t.Groups))
	for _, g := range t.Groups {
		titles = append(titles, fmt.Sprintf("%q", g.Title))
	}
	return strings.Join(titles, " > ")
}
