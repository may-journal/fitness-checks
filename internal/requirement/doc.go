// Package requirement reads requirement docs and the tests that prove them.
//
// A requirement doc copies this template into
// docs/requirements/NNNN-kebab-title.md. Each acceptance is numbered, with
// its GIVEN, WHEN and THEN items in caps. Write it as Biome formats Markdown,
// with blank lines around the -, so it never underlines the numerator as a
// heading. Nest by three spaces.
//
//	# 0001 Offline Sync
//
//	## Why
//
//	I can keep writing when signal drops or is lost
//
//	## Measurement
//
//	users who save locally
//
//	-
//
//	users who have lost connection
//
//	## Requirements
//
//	1. Saves offline
//	   1. GIVEN Writer has no network
//	      1. WHEN I edit an entry
//	         1. THEN it is saved locally
//	2. Keeps uploaded edits
//	   1. GIVEN Writer has edits saved while offline
//	      1. WHEN the network returns
//	         1. THEN the edits upload
//	      2. WHEN another device opens the entry
//	         1. THEN it shows the uploaded edits
package requirement

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/may-journal/fitness-runner/go/pkg/walkfs"
)

// IDLine is an ID and the line that declares it. An acceptance with a Given
// carries it, and only a well-ordered chain its Steps.
type IDLine struct {
	ID string
	// Name is a numbered acceptance's name, which its ID does not hold.
	Name      string
	Line      int
	Given     string
	GivenLine int
	Steps     []Step
	// Whens is every WHEN of the acceptance, numbered from 1 through all its
	// GIVENs, with its line and words. A malformed acceptance keeps it.
	Whens []Step
}

// Step is one When and its Then. A numbered step has an ID such as
// 0003.1.2, and a single step none, since its acceptance ID names it.
type Step struct {
	ID   string
	Line int
	When string
	Then string
}

// Document is one parsed requirement doc.
type Document struct {
	Path      string
	ID        string
	TitleLine int
	// Title is the H1 text after the ID, or empty when the H1 is malformed.
	Title       string
	Acceptances []IDLine
	// Gherkin reports whether the Requirements section states its
	// acceptances as numbered GIVEN, WHEN and THEN items read as Gherkin. A
	// doc without them holds the retired bullet form, which already fails.
	Gherkin bool
	// SourceLine is the line of the `Source:` line older docs end their
	// Measurement with, or 0. The check fails it, and the fix deletes it.
	SourceLine int
}

// IDs lists the doc's own ID followed by each acceptance ID and the IDs of
// its numbered steps.
func (d Document) IDs() []IDLine {
	ids := []IDLine{{ID: d.ID, Line: d.TitleLine}}
	for _, a := range d.Acceptances {
		ids = append(ids, a)
		for _, s := range a.Steps {
			if s.ID != "" {
				ids = append(ids, IDLine{ID: s.ID, Line: s.Line})
			}
		}
	}
	return ids
}

// line is a non-blank source line with its 1-based number.
type line struct {
	n    int
	text string
}

// section is a level-2 heading and the lines under it.
type section struct {
	name  string
	n     int
	lines []line
}

// sectionNames is every doc's exact section list, in order.
var sectionNames = []string{"Why", "Measurement", "Requirements"}

var (
	fileNamePattern = regexp.MustCompile(`^(\d{4})-[a-z0-9]+(?:-[a-z0-9]+)*\.md$`)
	titlePattern    = regexp.MustCompile(`^# (\d{4}) \S`)
	commentPattern  = regexp.MustCompile(`(?s)<!--.*?-->`)
)

// problems collects one doc's errors, each prefixed with its location.
type problems struct {
	path string
	errs []string
	// maxSteps is the most steps one acceptance may chain.
	maxSteps int
}

func (p *problems) add(n int, msg string) {
	p.errs = append(p.errs, At(p.path, n, msg))
}

// at formats a path:line message.
func At(file string, n int, msg string) string {
	return fmt.Sprintf("%s:%d: %s", file, n, msg)
}

// Load reads and parses every requirement doc. A doc it cannot read is left
// out and named in skipped.
func Load(root string, paths []string) (docs []Document, errs, skipped []string) {
	return LoadWith(root, paths, MaxSteps(root))
}

// LoadWith is Load with the step limit given, for a caller that loads many
// times in one run and reads the limit once.
func LoadWith(root string, paths []string, limit int) (docs []Document, errs, skipped []string) {
	for _, p := range paths {
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
		if err != nil {
			skipped = append(skipped, walkfs.Unreadable(p, err))
			continue
		}
		d, docErrs := ParseWith(p, string(b), limit)
		docs = append(docs, d)
		errs = append(errs, docErrs...)
	}
	return docs, errs, skipped
}

// Parse validates one doc's name, title, sections, measurement, and
// Acceptances, with the default step limit.
func Parse(file, body string) (Document, []string) {
	return ParseWith(file, body, DefaultMaxSteps)
}

// ParseWith is Parse with acceptances chaining at most maxSteps steps.
func ParseWith(file, body string, maxSteps int) (Document, []string) {
	p := &problems{path: file, maxSteps: maxSteps}
	head, sections := splitSections(contentLines(body))
	d := Document{Path: file}
	d.ID, d.TitleLine = checkNameAndTitle(p, file, head)
	d.Title = titleText(head)
	checkSectionNames(p, sections)
	byName := map[string]section{}
	for _, s := range sections {
		byName[s.name] = s
	}
	d.SourceLine = checkMeasurement(p, byName["Measurement"])
	d.Acceptances = parseRequirements(p, d.ID, byName["Requirements"])
	d.Gherkin = hasGherkin(byName["Requirements"])
	return d, p.errs
}

// contentLines returns the non-blank lines with comments and front matter
// removed, keeping original line numbers.
func contentLines(body string) []line {
	body = commentPattern.ReplaceAllStringFunc(body, func(c string) string {
		return strings.Repeat("\n", strings.Count(c, "\n"))
	})
	raw := strings.Split(body, "\n")
	var out []line
	for i := frontMatterEnd(raw); i < len(raw); i++ {
		if strings.TrimSpace(raw[i]) != "" {
			out = append(out, line{i + 1, strings.TrimRight(raw[i], " \t\r")})
		}
	}
	return out
}

// frontMatterEnd returns the index just past a leading --- block, or 0.
func frontMatterEnd(raw []string) int {
	if len(raw) == 0 || strings.TrimSpace(raw[0]) != "---" {
		return 0
	}
	for i := 1; i < len(raw); i++ {
		if strings.TrimSpace(raw[i]) == "---" {
			return i + 1
		}
	}
	return 0
}

// splitSections separates the lines before the first ## heading from each
// section.
func splitSections(lines []line) ([]line, []section) {
	var head []line
	var sections []section
	for _, l := range lines {
		if name, ok := strings.CutPrefix(l.text, "## "); ok {
			sections = append(sections, section{name: strings.TrimSpace(name), n: l.n})
			continue
		}
		if len(sections) == 0 {
			head = append(head, l)
			continue
		}
		sections[len(sections)-1].lines = append(sections[len(sections)-1].lines, l)
	}
	return head, sections
}

// checkNameAndTitle requires NNNN-kebab-title.md with one "# NNNN Title"
// line carrying the same ID, and returns that ID and the title's line.
func checkNameAndTitle(p *problems, file string, head []line) (string, int) {
	m := fileNamePattern.FindStringSubmatch(path.Base(file))
	n, title := titleLine(head)
	t := titlePattern.FindStringSubmatch(title)
	if m == nil || t == nil || t[1] != m[1] {
		p.add(n, "name the file NNNN-kebab-title.md and title it `# NNNN Title` with the same ID")
	}
	if m == nil {
		return "", n
	}
	return m[1], n
}

// titleText is the heading's words after its ID, or empty when the doc's
// one heading line is not `# NNNN Title`.
func titleText(head []line) string {
	_, text := titleLine(head)
	if t := titlePattern.FindStringSubmatch(text); t != nil {
		return strings.TrimSpace(text[len("# ")+len(t[1]):])
	}
	return ""
}

// titleLine returns the one line before the sections, or none.
func titleLine(head []line) (int, string) {
	if len(head) != 1 {
		return 1, ""
	}
	return head[0].n, head[0].text
}

// checkSectionNames requires exactly Why, Measurement, and Requirements, in
// that order, each with content.
func checkSectionNames(p *problems, sections []section) {
	var names []string
	empty := false
	for _, s := range sections {
		names = append(names, s.name)
		empty = empty || len(s.lines) == 0
	}
	if empty || strings.Join(names, ",") != strings.Join(sectionNames, ",") {
		p.add(1, "sections must be exactly ## Why, ## Measurement, ## Requirements, in that order, each with content")
	}
}
