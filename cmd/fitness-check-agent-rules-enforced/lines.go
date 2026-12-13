package main

// cspell:ignore agnivade

import (
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/agnivade/levenshtein"
)

// line is one prose line of agent Markdown and its 1-based number.
type line struct {
	n    int
	text string
}

var (
	// checkTag is a `{check: <name>}` tag; group 1 is the name.
	checkTag = regexp.MustCompile(`\{check:\s*([^}\s]*)\s*\}`)
	// planTag is a `{plan: <URL>}` tag; group 1 is the URL.
	planTag = regexp.MustCompile(`\{plan:\s*([^}\s]*)\s*\}`)
	// directive marks a line that states a rule: it says what an agent must
	// or must not do.
	directive = regexp.MustCompile(`(?i)\b(never|always|must|do not|don't|should|shall|avoid|forbids?|forbidden|bans?|banned|requires?|required)\b`)
	// codeSpan is inline code, such as a tag quoted as an example.
	codeSpan = regexp.MustCompile("`[^`]*`")
	// fence opens or closes a code block, whose lines hold no rules.
	fence = regexp.MustCompile("^\\s*(```|~~~)")
	// skipped is a line that holds no prose: a blank, a heading, a comment,
	// a table border or a link reference definition.
	skipped = regexp.MustCompile(`^\s*($|#|<!--|\|?\s*:?-{3,}|\[[^\]]+\]:\s)`)
)

// proseLines returns the lines of text that may state a rule, leaving out
// front matter, code blocks, headings, comments and blank lines.
func proseLines(text string) []line {
	var out []line
	s := reader{front: strings.HasPrefix(text, "---\n")}
	for i, raw := range strings.Split(text, "\n") {
		if s.prose(i, raw) {
			out = append(out, line{n: i + 1, text: strings.TrimSpace(raw)})
		}
	}
	return out
}

// reader tracks whether a line sits in front matter or a code block.
type reader struct {
	front, fenced bool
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
	return !r.fenced && !skipped.MatchString(raw)
}

// tag is one `{check:}` or `{plan:}` tag on a line.
type tag struct {
	kind, value string
}

// String is the tag as written.
func (t tag) String() string {
	return "{" + t.kind + ": " + t.value + "}"
}

// tagsOf returns the line's tags in order, checks first; a line may hold
// more than one. A tag inside a code span is an example, not a tag.
func tagsOf(text string) []tag {
	text = codeSpan.ReplaceAllString(text, " ")
	var out []tag
	for _, m := range checkTag.FindAllStringSubmatch(text, -1) {
		out = append(out, tag{"check", m[1]})
	}
	for _, m := range planTag.FindAllStringSubmatch(text, -1) {
		out = append(out, tag{"plan", m[1]})
	}
	return out
}

// isRule reports whether the line states a rule.
func isRule(text string) bool {
	return directive.MatchString(withoutTags(text))
}

// stripTags is the line without its tags, with single spaces.
func stripTags(text string) string {
	text = planTag.ReplaceAllString(checkTag.ReplaceAllString(text, " "), " ")
	return strings.Join(strings.Fields(text), " ")
}

// withoutTags is the line without its tags in lower case, so a tag change
// or a reflow reads as the same line.
func withoutTags(text string) string {
	return strings.ToLower(stripTags(text))
}

// changedLines returns the lines only now holds, and the lines only before
// holds, counted by text.
func changedLines(before, now string) (fresh []line, gone map[string]int) {
	gone = counts(proseLines(before))
	for _, l := range proseLines(now) {
		if gone[l.text] > 0 {
			gone[l.text]--
			continue
		}
		fresh = append(fresh, l)
	}
	return fresh, gone
}

// counts is how many times each line's text appears.
func counts(lines []line) map[string]int {
	out := map[string]int{}
	for _, l := range lines {
		out[l.text]++
	}
	return out
}

// rewordOf returns the gone line that text lightly edits, if any. A line
// equal to text but for its tags wins over a merely similar one.
func rewordOf(text string, gone map[string]int) (string, bool) {
	words := withoutTags(text)
	olds := slices.Sorted(maps.Keys(gone))
	if i := slices.IndexFunc(olds, func(old string) bool { return gone[old] > 0 && withoutTags(old) == words }); i >= 0 {
		return olds[i], true
	}
	i := slices.IndexFunc(olds, func(old string) bool { return gone[old] > 0 && similar(words, withoutTags(old)) })
	if i < 0 {
		return "", false
	}
	return olds[i], true
}

// similar reports whether a and b differ in at most a fifth of their letters.
// A typo fix or a reworded phrase does.
func similar(a, b string) bool {
	longest := max(len([]rune(a)), len([]rune(b)))
	return levenshtein.ComputeDistance(a, b)*5 <= longest
}
