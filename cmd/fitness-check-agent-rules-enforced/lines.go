package main

// cspell:ignore agnivade

import (
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/agnivade/levenshtein"
)

// block is one bullet, numbered step, table row or paragraph of agent
// Markdown, its wrapped lines joined. n is its first line, counted from 1.
type block struct {
	n    int
	text string
	// entry is set for a bullet or a table row, a rule whatever its words.
	entry bool
}

var (
	// tagOrCode is a `{check: <name>}` or `{plan: <URL>}` tag, its kind in
	// group 1 and value in group 2. Inline code matches too and fills neither.
	tagOrCode = regexp.MustCompile("`[^`]*`|" + `\{(check|plan):\s*([^}\s]*)\s*\}`)
	// directive marks a step or paragraph that states a rule: it says what an
	// agent must or must not do.
	directive = regexp.MustCompile(`(?i)\b(never|always|must|do not|don't|should|shall|avoid|forbids?|forbidden|bans?|banned|requires?|required)\b`)
	// fence opens or closes a code block, whose lines hold no rules.
	fence = regexp.MustCompile("^\\s*(```|~~~)")
	// skipped is a line that holds no prose: a blank, a heading, a comment, a
	// link reference definition or a thematic break.
	skipped = regexp.MustCompile(`^\s*($|#|<!--|\[[^\]]+\]:\s|([-*_]\s*){3,}$)`)
	// border is the line under a table's header row, when it holds a pipe.
	border = regexp.MustCompile(`^\s*\|?\s*:?-+:?\s*(\|\s*:?-+:?\s*)*\|?\s*$`)
	// quoted is a block quote's marker, which a list or table may sit behind.
	quoted = regexp.MustCompile(`^\s*(>\s?)+`)
	// bullet starts a list item, one inside a numbered step included.
	bullet = regexp.MustCompile(`^\s*(\d+[.)]\s+)*[-*+](\s|$)`)
	// step starts a numbered step.
	step = regexp.MustCompile(`^\s*\d+[.)]\s`)
	// cellEdge is the spacing around a table's pipes.
	cellEdge = regexp.MustCompile(`\s*\|\s*`)
)

// blocksOf returns the blocks of text that may state a rule, leaving out
// front matter, code blocks, headings, comments and table headers.
func blocksOf(text string) []block {
	r := reader{front: strings.HasPrefix(text, "---\n")}
	lines := strings.Split(text, "\n")
	for i, raw := range lines {
		switch {
		case !r.prose(i, raw):
			r.table, r.open = false, false
		case !r.table && isHeader(lines, i):
			r.table, r.open = true, false
		default:
			r.add(i+1, raw)
		}
	}
	return r.out
}

// isHeader reports whether line i is a table's header row.
func isHeader(lines []string, i int) bool {
	line := unquoted(lines[i])
	return strings.Contains(line, "|") && !bullet.MatchString(line) && i+1 < len(lines) && isBorder(lines[i+1])
}

// isBorder reports whether raw is the line under a table's header row.
func isBorder(raw string) bool {
	raw = unquoted(raw)
	return strings.Contains(raw, "|") && border.MatchString(raw)
}

// unquoted is raw without its block quote marker.
func unquoted(raw string) string {
	return quoted.ReplaceAllString(raw, "")
}

// reader gathers blocks and tracks where the next line sits.
type reader struct {
	front, fenced bool
	// table is set inside a table, whose rows may start with no pipe.
	table bool
	// open is set while the last block may wrap onto the next line.
	open bool
	out  []block
}

// prose reports whether line i, raw, may state a rule, and moves past
// front matter and fences.
func (r *reader) prose(i int, raw string) bool {
	if r.front {
		r.front = i == 0 || strings.TrimSpace(raw) != "---"
		return false
	}
	if fence.MatchString(raw) {
		r.fenced = !r.fenced
		return false
	}
	return !r.fenced && !skipped.MatchString(unquoted(raw))
}

// add starts a block at line n, or wraps raw onto the open one.
func (r *reader) add(n int, raw string) {
	line := strings.TrimSpace(unquoted(raw))
	k := r.kindOf(line)
	r.table = r.table && k == row
	if k == wrapped {
		r.out[len(r.out)-1].text += " " + line
		return
	}
	r.out = append(r.out, block{n: n, text: strings.TrimSpace(raw), entry: k == item || k == row})
	r.open = k != row
}

// kind is what a line starts, or wrapped when it continues the open block.
type kind int

const (
	paragraph kind = iota
	numbered
	item
	row
	wrapped
)

// kindOf is the kind of line, given what the lines before it opened.
func (r *reader) kindOf(line string) kind {
	switch {
	case bullet.MatchString(line):
		return item
	case step.MatchString(line):
		return numbered
	case r.isRow(line):
		return row
	case r.open:
		return wrapped
	}
	return paragraph
}

// isRow reports whether line, no list item, is a table row.
func (r *reader) isRow(line string) bool {
	return r.table || strings.HasPrefix(line, "|")
}

// tag is one `{check:}` or `{plan:}` tag on a block.
type tag struct {
	kind, value string
}

// String is the tag as written.
func (t tag) String() string {
	return "{" + t.kind + ": " + t.value + "}"
}

// tagsOf returns the text's tags in order; it may hold more than one. A tag
// inside a code span is an example, not a tag.
func tagsOf(text string) []tag {
	var out []tag
	for _, m := range tagOrCode.FindAllStringSubmatch(text, -1) {
		if m[1] != "" {
			out = append(out, tag{m[1], m[2]})
		}
	}
	return out
}

// isRule reports whether the block states a rule. A bullet or table row with
// any words does, and a step or paragraph with a directive word.
func isRule(b block) bool {
	words := stripTags(b.text)
	if b.entry {
		return strings.ContainsFunc(words, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) })
	}
	return directive.MatchString(words)
}

// stripTags is the text without its tags, runs of spaces or spaces beside a
// pipe. A change of tags or spacing then reads as the same text.
func stripTags(text string) string {
	text = tagOrCode.ReplaceAllStringFunc(text, func(s string) string {
		if strings.HasPrefix(s, "`") {
			return s
		}
		return " "
	})
	return cellEdge.ReplaceAllString(strings.Join(strings.Fields(text), " "), "|")
}

// changedBlocks returns the blocks only now holds, and the texts only before
// holds. A block whose spacing alone changed is in both.
func changedBlocks(before, now string) (fresh []block, gone lost) {
	for _, b := range blocksOf(before) {
		gone = append(gone, b.text)
	}
	for _, b := range blocksOf(now) {
		if !gone.claim(func(old string) bool { return unchanged(old, b.text) }) {
			fresh = append(fresh, b)
		}
	}
	return fresh, gone
}

// unchanged reports whether a and b differ in spacing alone.
func unchanged(a, b string) bool {
	return stripTags(a) == stripTags(b) && slices.Equal(tagsOf(a), tagsOf(b))
}

// lost holds the texts a change took out of agent Markdown.
type lost []string

// claim takes the first text that fits out of l and reports whether any did.
// One lost line then accounts for one new line.
func (l *lost) claim(fits func(old string) bool) bool {
	i := slices.IndexFunc(*l, fits)
	if i >= 0 {
		*l = slices.Delete(*l, i, i+1)
	}
	return i >= 0
}

// similar reports whether a and b differ in at most a fifth of their letters,
// tags aside. A reworded rule that lost its tag does.
func similar(a, b string) bool {
	a, b = strings.ToLower(stripTags(a)), strings.ToLower(stripTags(b))
	longest := max(len([]rune(a)), len([]rune(b)))
	return levenshtein.ComputeDistance(a, b)*5 <= longest
}
