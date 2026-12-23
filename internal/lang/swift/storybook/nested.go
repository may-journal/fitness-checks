package storybook

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/may-journal/fitness-checks/internal/requirement"
)

// shownID is the acceptance or WHEN ID a page name starts with, or "".
func shownID(name string) string {
	for _, pattern := range []func(string) []string{pageName.FindStringSubmatch, nestedName.FindStringSubmatch} {
		if m := pattern(name); m != nil {
			return m[1]
		}
	}
	return ""
}

// parentID is the acceptance ID of the WHEN a page name starts with, or ""
// when it starts with none.
func parentID(name string) string {
	if m := nestedName.FindStringSubmatch(name); m != nil {
		return m[2]
	}
	return ""
}

// nestedKey files that some page names a WHEN of acceptance id.
func nestedKey(id string) string {
	return id + ".*"
}

// whenIDs is the set of WHEN IDs the docs define.
func whenIDs(docs []requirement.Document) map[string]bool {
	ids := map[string]bool{}
	for _, d := range docs {
		for _, a := range d.Acceptances {
			for _, w := range a.Whens {
				ids[w.ID] = true
			}
		}
	}
	return ids
}

// missingFrom is the finding for acceptance a when no page shows it. Beside
// nested pages, it is one finding for each WHEN without its own.
func missingFrom(doc string, a requirement.IDLine, shown map[string]bool) []string {
	if shown[a.ID] {
		return nil
	}
	if !shown[nestedKey(a.ID)] || len(a.Whens) == 0 {
		return []string{noPage(doc, a.Line, "acceptance", a.ID)}
	}
	return missingWhens(doc, a.Whens, shown)
}

// missingWhens is a finding for each of whens that no page shows.
func missingWhens(doc string, whens []requirement.Step, shown map[string]bool) []string {
	var out []string
	for _, w := range whens {
		if !shown[w.ID] {
			out = append(out, noPage(doc, w.Line, "WHEN", w.ID))
		}
	}
	return out
}

// noPage is the finding for the acceptance or WHEN id, declared at line n of
// doc, that no page shows.
func noPage(doc string, n int, what, id string) string {
	return fmt.Sprintf("%s:%d - %s %s has no Storybook page; add one named %q", doc, n, what, id, id+" <label>")
}

// mixedPages is a finding for each page of a whole acceptance that nested
// pages show too, naming the first of those.
func mixedPages(ids []string, shown map[string][]page) []string {
	var out []string
	for _, id := range ids {
		nested := nestedPages(id, shown)
		if len(nested) == 0 {
			continue
		}
		for _, p := range shown[id] {
			out = append(out, fmt.Sprintf("%s - page %q shows all of %s beside page %q at %s; keep one page for the acceptance or one for each WHEN, never both",
				p.at(), p.name, id, nested[0].name, nested[0].at()))
		}
	}
	return out
}

// nestedPages lists the pages that show a WHEN of acceptance id, by file and
// line.
func nestedPages(id string, shown map[string][]page) []page {
	var out []page
	for _, pages := range shown {
		for _, p := range pages {
			if parentID(p.name) == id {
				out = append(out, p)
			}
		}
	}
	slices.SortFunc(out, func(a, b page) int { return cmp.Or(strings.Compare(a.file, b.file), a.line-b.line) })
	return out
}

// nestedFinding is the finding for a page named by a WHEN the docs lack, or
// "".
func nestedFinding(name string, ids []string, whens map[string]bool) string {
	id, parent := shownID(name), parentID(name)
	if whens[id] {
		return ""
	}
	if !slices.Contains(ids, parent) {
		return undefined(name, id)
	}
	last := 0
	for whens[fmt.Sprintf("%s.%d", parent, last+1)] {
		last++
	}
	return fmt.Sprintf("page %q names %s, but %s has %d WHENs, counted from 1 through all its GIVENs; name the page by one of them", name, id, parent, last)
}

// undefined is the finding for a page name whose ID no doc defines.
func undefined(name, id string) string {
	return fmt.Sprintf("page %q names %s, which no doc in %s defines; use an acceptance ID from those docs", name, id, strings.TrimSuffix(requirement.Dir, "/"))
}
