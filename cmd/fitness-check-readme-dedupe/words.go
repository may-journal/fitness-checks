package main

import (
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/may-journal/fitness-runner/go/pkg/mdx"
)

// minWords is the fewest words a sentence needs before a copy of it counts.
const minWords = 3

// word is one normalized word, the line it sits on, and whether it closes a
// sentence.
type word struct {
	text string
	line int
	end  bool
}

// unit is a run of words read as one block: a paragraph, a list item or a
// comment group.
type unit []word

// Links and bare URLs say where a fact lives, so they never count as a copy.
// A code span reads as one word, so a period inside it closes no sentence.
var (
	codeSpan = regexp.MustCompile("`[^`]+`")
	link     = regexp.MustCompile(`!?\[[^\]]*\]\([^)]*\)`)
	bareURL  = regexp.MustCompile(`https?://\S+`)
)

// abbreviations end in a period that closes no sentence.
var abbreviations = []string{"e.g.", "i.e.", "etc.", "vs.", "cf."}

// words splits the text of line n into normalized words: lower case, with
// Markdown marks, punctuation and links left out.
func words(text string, n int) unit {
	text = bareURL.ReplaceAllString(link.ReplaceAllString(text, " "), " ")
	text = codeSpan.ReplaceAllStringFunc(text, func(span string) string { return " " + strings.Map(keep, span) + " " })
	var out unit
	for _, field := range strings.Fields(text) {
		norm := strings.Map(keep, field)
		switch {
		case norm != "":
			out = append(out, word{text: norm, line: n, end: closes(field)})
		case len(out) > 0 && closes(field):
			// A stop left behind by a link or code span ends the word before it.
			out[len(out)-1].end = true
		}
	}
	return out
}

// keep keeps the letters and digits of a word and drops the rest.
func keep(r rune) rune {
	if unicode.IsLetter(r) || unicode.IsDigit(r) {
		return unicode.ToLower(r)
	}
	return -1
}

// closes reports whether field ends a sentence, past any closing marks.
func closes(field string) bool {
	lower := strings.ToLower(field)
	for _, a := range abbreviations {
		if strings.HasSuffix(lower, a) {
			return false
		}
	}
	t := strings.TrimRight(field, "*_`)\"'")
	return strings.HasSuffix(t, ".") || strings.HasSuffix(t, "!") || strings.HasSuffix(t, "?")
}

// sentences splits u at each word that closes a sentence, keeping those of
// at least minWords words.
func sentences(u unit) []unit {
	var out []unit
	start := 0
	for i, w := range u {
		if !w.end && i < len(u)-1 {
			continue
		}
		if s := u[start : i+1]; len(s) >= minWords {
			out = append(out, s)
		}
		start = i + 1
	}
	return out
}

// markdownUnits reads the prose of a Markdown file as units. Code fences,
// headings and table rows hold none, and each list item is its own unit.
func markdownUnits(content string) []unit {
	r := reader{blank: true}
	for _, l := range mdx.NonFencedLines(blankHidden(content)) {
		r.line(l.Text, l.Num)
	}
	r.flush()
	return r.units
}

// reader gathers the units of a Markdown file line by line.
type reader struct {
	units []unit
	cur   unit
	// blank and code say whether the last line was blank or indented code.
	blank, code bool
}

// line adds line n to the unit it belongs to. Indented code after a blank
// line holds no prose.
func (r *reader) line(text string, n int) {
	r.code = codeLine(text) && (r.blank || r.code)
	r.blank = strings.TrimSpace(text) == ""
	if r.code {
		r.flush()
		return
	}
	t, opens := prose(text)
	if opens {
		r.flush()
	}
	r.cur = append(r.cur, words(t, n)...)
}

// flush closes the unit being gathered.
func (r *reader) flush() {
	if len(r.cur) > 0 {
		r.units = append(r.units, r.cur)
	}
	r.cur = nil
}

// hidden matches front matter at the top of a file and HTML comments, which
// a reader never sees.
var hidden = regexp.MustCompile(`(?s)\A---\n.*?\n---\n|<!--.*?-->`)

// blankHidden blanks what hidden matches, keeping its line breaks so line
// numbers hold.
func blankHidden(content string) string {
	return hidden.ReplaceAllStringFunc(content, func(s string) string { return strings.Repeat("\n", strings.Count(s, "\n")) })
}

// prose is the text a Markdown line adds to a unit, and whether the line
// opens a new one. A blank line, heading, table row or HTML tag adds nothing.
func prose(line string) (string, bool) {
	t := strings.TrimSpace(line)
	if t == "" || strings.ContainsRune("#|<", rune(t[0])) {
		return "", true
	}
	t = strings.TrimSpace(strings.TrimPrefix(t, ">"))
	if item, ok := mdx.ListItem(t); ok {
		return withoutKeyword(item), true
	}
	return t, false
}

// withoutKeyword is a list item without the Gherkin keyword a requirement step
// opens with, so the step reads as the sentence it states.
func withoutKeyword(item string) string {
	word, rest, _ := strings.Cut(item, " ")
	if slices.Contains([]string{"GIVEN", "WHEN", "THEN", "AND"}, word) {
		return rest
	}
	return item
}

// indented reports whether text opens with the indent of a code block.
func indented(text string) bool {
	return strings.HasPrefix(text, "    ") || strings.HasPrefix(text, "\t")
}

// codeLine reports whether text is indented like code and is no list item,
// which a loose list indents as deep.
func codeLine(text string) bool {
	_, item := mdx.ListItem(strings.TrimSpace(text))
	return indented(text) && !item
}
