package main

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/may-journal/fitness-checks/internal/findings"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
	"github.com/may-journal/fitness-runner/go/pkg/mdx"
)

// The rule a structural finding names and its next step.
const (
	shapeRule = "readme-holds-more-than-links"
	shapeFix  = "delete it, or move it into the Go doc comment on the code it describes; " +
		"`fitness readme-dedupe --fix` deletes each such line"
)

// sectionFix is the next step for a heading no check needs.
const sectionFix = "delete the section, or move it into the Go doc comment on the code it describes; `fitness readme-dedupe --fix` deletes it"

// summaryFix is the next step for a summary of more than one sentence.
const summaryFix = "keep its first sentence and move the rest into the Go doc comment on the code it describes; `fitness readme-dedupe --fix` cuts it"

// maxLabelWords is the most words a link line may hold outside its links.
const maxLabelWords = 4

// heading matches a Markdown heading, with its hashes in group 1 and its text
// in group 2.
var heading = regexp.MustCompile(`^(#{1,6})\s+(.*?)\s*#*\s*$`)

// cut is what the fix does to one line: delete it, or keep only its first
// sentence.
type cut struct {
	line  int
	first string
}

// layout is what the structural rule found in one README. It holds the
// findings, the cuts that fix them, and the lines a code block keeps.
type layout struct {
	found  []checkkit.Finding
	cuts   []cut
	exempt map[int]bool
}

// shape judges the README at rel, past its front matter and HTML comments. A
// README holds an H1 title, a one-sentence summary line, link lines, and the
// sections the config keeps.
func shape(rel, text string, opts options) layout {
	w := walker{rel: rel, opts: opts, l: layout{exempt: map[int]bool{}}}
	for i, line := range strings.Split(blankHidden(text), "\n") {
		w.line(i+1, strings.TrimRight(line, "\r"))
	}
	return w.l
}

// walker reads a README line by line.
type walker struct {
	rel  string
	opts options
	l    layout
	// titled, summary and summaryDone track the title and summary. Sectioned
	// is set once a later heading is read.
	titled, summary, summaryDone, sectioned bool
	// sum is the summary paragraph, once its first line is read.
	sum summaryText
	// fence is the open code fence, and kept whether its section keeps code.
	fence string
	kept  bool
	// drop is the depth of a section the fix deletes, 0 for none.
	drop int
	// inKept is whether the current section is one the config names.
	inKept bool
}

// line judges line n.
func (w *walker) line(n int, text string) {
	switch {
	case w.fenced(n, text), w.headingLine(n, text):
	case w.drop > 0:
		w.cut(n)
	default:
		w.text(n, strings.TrimSpace(text))
	}
}

// fenced handles a line in or opening a code fence, reporting whether it did.
// A fence outside a kept section fails once, at its opening line, and the fix
// deletes all of it.
func (w *walker) fenced(n int, text string) bool {
	open, isFence := fenceStep(w.fence, text)
	if w.fence == "" && !isFence {
		return false
	}
	if w.fence == "" {
		w.openFence(n)
	}
	w.fence = open
	w.l.exempt[n] = true
	if !w.kept {
		w.cut(n)
	}
	return true
}

// openFence judges a code block that opens at line n.
func (w *walker) openFence(n int) {
	w.kept = w.inKept
	if !w.kept && w.drop == 0 {
		w.fail(n, "holds a code block outside the sections a check keeps", shapeFix)
	}
}

// headingLine judges a heading at line n, reporting whether text is one.
func (w *walker) headingLine(n int, text string) bool {
	m := heading.FindStringSubmatch(strings.TrimSpace(text))
	if m == nil {
		return false
	}
	if !w.nested(n, len(m[1])) {
		w.open(n, len(m[1]), m[2])
	}
	return true
}

// open reads a heading of depth and text name at line n, outside any dropped
// section. It is the title or a new section.
func (w *walker) open(n, depth int, name string) {
	w.drop = 0
	if depth == 1 && !w.titled && !w.summary {
		w.titled = true
		return
	}
	w.section(n, depth, name)
}

// nested cuts a heading inside a dropped section, reporting whether it was
// one.
func (w *walker) nested(n, depth int) bool {
	if w.drop == 0 || depth <= w.drop {
		return false
	}
	w.cut(n)
	return true
}

// section opens the section a heading of depth and text name starts at line
// n. A section the config does not name fails, and the fix deletes it all.
func (w *walker) section(n, depth int, name string) {
	w.sectioned, w.summaryDone, w.inKept = true, true, false
	if depth == 2 && w.keeps(name) {
		w.inKept = true
		return
	}
	w.fail(n, "holds a heading no check needs", sectionFix)
	w.cut(n)
	w.drop = depth
}

// keeps reports whether the config keeps the section name.
func (w *walker) keeps(name string) bool {
	return slices.ContainsFunc(w.opts.Sections, func(s section) bool { return s.Heading == name })
}

// text judges a line of text at line n, t trimmed.
func (w *walker) text(n int, t string) {
	switch {
	case t == "":
		w.summaryDone = w.summary
	case w.summaryTakes(t):
		w.summaryLine(n, t)
	case linkLine(t):
	default:
		w.fail(n, "holds text that is no title, summary or link", shapeFix)
		w.cut(n)
	}
}

// inSummary reports whether a text line belongs to the summary paragraph.
func (w *walker) inSummary() bool { return w.titled && !w.sectioned && !w.summaryDone }

// summaryTakes reports whether t belongs to the summary paragraph. Any text
// but a link line does, and a link line does while the sentence is open.
func (w *walker) summaryTakes(t string) bool {
	if !w.inSummary() {
		return false
	}
	return w.summaryOpen(t) || !linkLine(t)
}

// summaryOpen reports whether t continues a summary whose first sentence has
// not ended. A list item starts a block of its own, so it never continues one.
func (w *walker) summaryOpen(t string) bool {
	_, item := mdx.ListItem(t)
	return w.summary && !w.sum.ended && !item
}

// summaryLine judges a line of the paragraph under the title. A line past the
// first fails, and until the first sentence ends its words join the summary.
func (w *walker) summaryLine(n int, t string) {
	quote, body := quoted(t)
	if !w.summary {
		w.summary = true
		w.sum = summaryText{start: n, quote: quote, text: body, cut: -1}
		w.judgeSummary()
		return
	}
	w.fail(n, "runs the summary past one line", shapeFix)
	w.cut(n)
	if w.summaryOpen(t) {
		w.sum.text = strings.TrimSpace(w.sum.text + " " + body)
		w.sum.joined = true
		w.judgeSummary()
	}
}

// judgeSummary fails a summary that holds more than one sentence. The cut on
// its first line keeps the whole first sentence.
func (w *walker) judgeSummary() {
	first, ended, more := sentenceOf(w.sum.text)
	w.sum.ended = ended
	if more && !w.sum.more {
		w.sum.more = true
		w.fail(w.sum.start, "runs the summary past one sentence", summaryFix)
	}
	if more || w.sum.joined {
		w.cutSummary(first)
	}
}

// cutSummary makes the cut on the summary's first line keep only first.
func (w *walker) cutSummary(first string) {
	if w.sum.cut < 0 {
		w.l.cuts = append(w.l.cuts, cut{line: w.sum.start})
		w.sum.cut = len(w.l.cuts) - 1
	}
	w.l.cuts[w.sum.cut].first = w.sum.quote + first
}

// summaryText is the summary paragraph read so far. It holds the first
// line, the quote marker, the bare text and the index of the cut.
type summaryText struct {
	start int
	quote string
	text  string
	cut   int
	// ended, more and joined record whether the first sentence has ended,
	// whether text follows it, and whether a later line joined it.
	ended, more, joined bool
}

// quoted splits a block quote line into its "> " marker and its text. A line
// that is no quote has no marker.
func quoted(t string) (string, string) {
	if rest, ok := strings.CutPrefix(t, ">"); ok {
		return "> ", strings.TrimSpace(rest)
	}
	return "", t
}

// cut marks line n for the fix to delete.
func (w *walker) cut(n int) { w.l.cuts = append(w.l.cuts, cut{line: n}) }

// fail records a finding at line n, with what fails and its next step.
func (w *walker) fail(n int, what, next string) {
	w.l.found = append(w.l.found, findings.At(w.rel, n, findings.Problem{Rule: shapeRule, Message: what, Fix: next}))
}

// fenceStep is the fence open after line, given the fence open before it,
// and whether line is a fence.
func fenceStep(open, line string) (string, bool) {
	mark := fenceMark(line)
	switch {
	case mark == "":
		return open, false
	case open == "":
		return mark, true
	case shuts(open, mark, line):
		return "", true
	}
	return open, false
}

// fenceMark is the run of three or more backticks or tildes that opens line,
// or "" when it opens with none.
func fenceMark(line string) string {
	t := strings.TrimSpace(line)
	mark := t[:len(t)-len(strings.TrimLeft(t, "`~"))]
	if len(mark) < 3 || strings.Trim(mark, mark[:1]) != "" {
		return ""
	}
	return mark
}

// shuts reports whether mark, opening line, closes the fence open: the same
// character, at least as long, with nothing after it.
func shuts(open, mark, line string) bool {
	rest := strings.TrimSpace(strings.TrimSpace(line)[len(mark):])
	return mark[0] == open[0] && len(mark) >= len(open) && rest == ""
}

// linkLine reports whether t, a list item or a plain line, holds a link and
// at most maxLabelWords words outside its links. A URL alone, bare or in
// angle brackets, is a link too, as GitHub renders it.
func linkLine(t string) bool {
	if item, ok := mdx.ListItem(t); ok {
		t = item
	}
	if loneURL.MatchString(t) {
		return true
	}
	if !link.MatchString(t) {
		return false
	}
	return mdx.WordCount(link.ReplaceAllString(t, " ")) <= maxLabelWords
}

// loneURL matches a line that is one http or https URL and nothing else.
var loneURL = regexp.MustCompile(`^(https?://\S+|<https?://[^>\s]+>)$`)

// sentenceEnd matches the stop that ends a sentence, in text whose links,
// code spans and abbreviations are masked.
var sentenceEnd = regexp.MustCompile(`[.!?](\s|$)`)

// sentenceOf is t's first sentence, whether a stop ends it, and whether more
// text follows it. With no stop the sentence is all of t.
func sentenceOf(t string) (string, bool, bool) {
	masked := link.ReplaceAllStringFunc(t, blankOut)
	masked = codeSpan.ReplaceAllStringFunc(masked, blankOut)
	for _, a := range abbreviations {
		masked = strings.ReplaceAll(masked, a, strings.Repeat("x", len(a)))
	}
	loc := sentenceEnd.FindStringIndex(masked)
	if loc == nil {
		return t, false, false
	}
	if strings.TrimSpace(t[loc[0]+1:]) == "" {
		return t, true, false
	}
	return t[:loc[0]+1], true, true
}

// blankOut replaces s with as many letters, so offsets hold.
func blankOut(s string) string { return strings.Repeat("x", len(s)) }

// shapeLine renders a structural finding as its line, what fails and the
// next step.
func shapeLine(f checkkit.Finding) string {
	return fmt.Sprintf("%s:%d: %s. Next: %s.", f.File, f.Line, f.Message, f.Fix)
}
