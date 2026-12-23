package storybook

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/may-journal/fitness-checks/internal/packages"
	"github.com/may-journal/fitness-checks/internal/requirement"
	"github.com/may-journal/fitness-runner/go/pkg/lang/swift"
)

var (
	// branchCall matches a `StorybookBranch(` or `StorybookBranches(` call,
	// capturing the ending that tells them apart.
	branchCall = regexp.MustCompile(`\bStorybookBranch(es)?\s*\(`)
	// ownWords is a `requirements:` argument label, which gives a call words
	// other than those of the repo's docs.
	ownWords = regexp.MustCompile(`^\s*requirements\s*:`)
	// whenID matches a whole WHEN ID.
	whenID = regexp.MustCompile(`^[0-9]{4}\.[0-9]+\.[0-9]+$`)
)

// exampleWhen is the WHEN ID a finding shows as an example.
const exampleWhen = "0001.1.2"

// declared is what Swift files declare for Storybook.
type declared struct {
	pages    []page
	groups   []call
	branches []call
}

// call is one `StorybookBranches` or `StorybookBranch` call that shows the
// repo's own docs.
type call struct {
	page
	// what names the call in a finding.
	what string
	// start and end are where the call sits in its file.
	start, end int
	// group is the acceptance ID of the call this one is in, or "".
	group string
}

// with joins what d and more declare.
func (d declared) with(more declared) declared {
	return declared{
		pages:    append(d.pages, more.pages...),
		groups:   append(d.groups, more.groups...),
		branches: append(d.branches, more.branches...),
	}
}

// owned keeps what is declared in files that package root r owns.
func (d declared) owned(roots []string, r string) declared {
	return declared{
		pages:    ownedBy(roots, r, d.pages, func(p page) string { return p.file }),
		groups:   ownedBy(roots, r, d.groups, func(c call) string { return c.file }),
		branches: ownedBy(roots, r, d.branches, func(c call) string { return c.file }),
	}
}

// ownedBy keeps the items whose file package root r owns.
func ownedBy[T any](roots []string, r string, items []T, file func(T) string) []T {
	return slices.DeleteFunc(slices.Clone(items), func(item T) bool { return packages.Of(roots, file(item)) != r })
}

// branchCalls reads one file's `StorybookBranches` calls, then its
// `StorybookBranch` calls. A call that passes `requirements:` shows other
// words than the repo's docs, so it is left out with all it holds.
func branchCalls(file, src, code string, starts map[int]swift.Literal) (groups, branches []call) {
	var other []call
	for _, m := range branchCall.FindAllStringSubmatchIndex(code, -1) {
		c := readCall(src, code, m[1], starts)
		c.file, c.line, c.start = file, strings.Count(code[:m[0]], "\n")+1, m[0]
		c.what = strings.TrimSpace(code[m[0]:m[1]-1]) + "(" + shown(c.page) + ")"
		switch {
		case passesWords(code, m[1]):
			other = append(other, c)
		case m[2] >= 0:
			groups = append(groups, c)
		default:
			branches = append(branches, c)
		}
	}
	return without(groups, other), within(without(branches, other), groups)
}

// readCall reads the ID a call whose arguments start at i passes first, and
// its code.
func readCall(src, code string, i int, starts map[int]swift.Literal) call {
	var c call
	c.name, c.kind = titleArg(src, skipSpace(src, i), closing(code, i), starts)
	c.end = callEnd(code, i-1)
	c.body = squash(src[i:c.end])
	return c
}

// shown is how a call writes its ID: quoted, or as the expression it is.
func shown(p page) string {
	if p.kind == literal {
		return fmt.Sprintf("%q", p.name)
	}
	return p.name
}

// passesWords reports whether the call whose arguments start at i passes
// `requirements:`.
func passesWords(code string, i int) bool {
	end := closing(code, i)
	return slices.ContainsFunc(topLevelArgs(code, i, end), func(at int) bool { return ownWords.MatchString(code[at:end]) })
}

// without drops the calls that sit in or are one of outer.
func without(calls, outer []call) []call {
	return slices.DeleteFunc(calls, func(c call) bool { return holder(c, outer) != nil })
}

// within gives each branch the acceptance ID of the group it sits in.
func within(branches, groups []call) []call {
	for i, b := range branches {
		if g := holder(b, groups); g != nil {
			branches[i].group = g.name
		}
	}
	return branches
}

// holder is the call of outer that c sits in, or nil.
func holder(c call, outer []call) *call {
	i := slices.IndexFunc(outer, func(o call) bool { return holds(o, c) })
	if i < 0 {
		return nil
	}
	return &outer[i]
}

// holds reports whether c, of the same file as outer, sits in outer or is it.
func holds(outer, c call) bool {
	return outer.start <= c.start && c.end <= outer.end
}

// callEnd returns where the call whose arguments may open at or after i
// ends, with its trailing closure.
func callEnd(code string, i int) int {
	for _, open := range []byte{'(', '{'} {
		if at := skipSpace(code, i); at < len(code) && code[at] == open {
			i = min(closing(code, at+1)+1, len(code))
		}
	}
	return i
}

// squash leaves one space for each run of white space, so a reformatted call
// reads the same.
func squash(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// judgeBranches returns a finding for each branch ID that differs from the
// docs, and each WHEN that a page of branches leaves out.
func judgeBranches(docs []requirement.Document, read declared) []string {
	ids, whens := acceptances(docs), whenIDs(docs)
	var out []string
	for _, g := range read.groups {
		out = append(out, prefixed(g, groupFinding(g, ids))...)
		out = append(out, prefixed(g, leftOut(docs, g, read.branches)...)...)
	}
	for _, b := range read.branches {
		out = append(out, prefixed(b, branchFinding(b, ids, whens))...)
	}
	return out
}

// prefixed puts where c is before each finding, dropping empty ones.
func prefixed(c call, findings ...string) []string {
	var out []string
	for _, f := range findings {
		if f != "" {
			out = append(out, c.at()+" - "+f)
		}
	}
	return out
}

// groupFinding is the finding for a group whose ID is no acceptance of the
// docs, or "".
func groupFinding(g call, ids []string) string {
	if finding := notPlain(g, "acceptance", "0001.1"); finding != "" || slices.Contains(ids, g.name) {
		return finding
	}
	return undefined(g.what, g.name)
}

// notPlain is the finding for a call whose ID is no plain literal, or "".
func notPlain(c call, what, example string) string {
	if c.kind == literal {
		return ""
	}
	return fmt.Sprintf("%s has no plain literal ID; write the %s ID, such as %q", c.what, what, example)
}

// leftOut is a finding for each WHEN of group g's acceptance that no branch
// in it shows.
func leftOut(docs []requirement.Document, g call, branches []call) []string {
	var out []string
	for _, w := range whensOf(docs, g.name) {
		if !slices.ContainsFunc(branches, func(b call) bool { return b.name == w.ID && b.file == g.file && holds(g, b) }) {
			out = append(out, fmt.Sprintf("%s leaves out WHEN %s, %q; add StorybookBranch(%q)", g.what, w.ID, w.When, w.ID))
		}
	}
	return out
}

// whensOf lists the WHENs of acceptance id.
func whensOf(docs []requirement.Document, id string) []requirement.Step {
	for _, d := range docs {
		for _, a := range d.Acceptances {
			if a.ID == id {
				return a.Whens
			}
		}
	}
	return nil
}

// branchFinding is the finding for a branch whose ID is no WHEN of the docs
// or of the group it sits in, or "".
func branchFinding(b call, ids []string, whens map[string]bool) string {
	return cmp.Or(notPlain(b, "WHEN", exampleWhen), noWhen(b), outsideGroup(b), whenFinding(b.what, "use the ID of", b.name, ids, whens))
}

// noWhen is the finding for a branch whose ID is not in the form of a WHEN's,
// or "".
func noWhen(b call) string {
	if whenID.MatchString(b.name) {
		return ""
	}
	return fmt.Sprintf("%s does not name a WHEN; write its ID, such as %q", b.what, exampleWhen)
}

// outsideGroup is the finding for a branch in the group of another
// acceptance, or "".
func outsideGroup(b call) string {
	if b.group == "" || parentID(b.name) == b.group {
		return ""
	}
	return fmt.Sprintf("%s is in StorybookBranches(%q), which shows only the WHENs of %s", b.what, b.group, b.group)
}
