package textfile

import (
	"path"
	"regexp"
	"strings"
)

// Line is one line of copy in a file that is not Markdown.
type Line struct {
	// Num is the 1-based line of the file the copy sits on.
	Num int
	// Text is the copy without its list marker.
	Text string
	// Item marks a list item, such as a bullet line.
	Item bool
	// Cont marks a line that carries on the paragraph of the line before it.
	Cont bool
	// Gap marks a line after a blank line, or the first line of a value, which opens a new paragraph or list.
	Gap bool
	// Start marks the first line of one value a parser read, which stands apart from every other value.
	Start bool
	// Heading marks a line that heads the copy after it, as a section heading does in Markdown.
	Heading bool
	// Indent is the width of the white space before the line, which tells how deep a list item sits.
	Indent int
	// Value marks a value a parser found, which may hold a command or a formula.
	Value bool
}

// bullet is a list marker that opens a line of plain copy.
var bullet = regexp.MustCompile(`^(?:[-*+•‣◦·]|\d+[.)])\s+(.*)$`)

// Lines returns the copy of a file that is not Markdown: a parser's values, or each line when it reads as text.
// A source file gives none, since its comments are read apart.
func Lines(f File) []Line {
	if lines, ok := structured(f); ok {
		return lines
	}
	if f.Code() {
		return nil
	}
	return plainLines(f.Text)
}

// byExt holds the parser of each format told by its extension.
var byExt = map[string]func(text string) ([]Line, bool){
	".strings": func(text string) ([]Line, bool) { return stringsLines(text), true },
	".csv":     commaLines,
	".tsv":     tabLines,
	".yml":     yamlLines,
	".yaml":    yamlLines,
}

// The first characters that tell a format by content: JSON opens with a bracket, and markup with a tag or an XML declaration.
var (
	jsonLead   = regexp.MustCompile(`^\s*[{\[]`)
	markupLead = regexp.MustCompile(`^\s*<(?:[A-Za-z]|!--|!(?i:doctype)|\?xml)`)
)

// structured reads f with the parser its content or extension names, and reports whether one read it.
func structured(f File) ([]Line, bool) {
	ext := strings.ToLower(path.Ext(f.Rel))
	if lines, ok := jsonLines(f.Text, ext == ".xcstrings"); ok {
		return lines, true
	}
	if markupLead.MatchString(f.Text) {
		return markupLines(f.Text), true
	}
	if parse, ok := byExt[ext]; ok {
		return parse(f.Text)
	}
	return nil, false
}

// Paragraphs joins each line of copy with the lines that carry it on.
func Paragraphs(lines []Line) []Line {
	var out []Line
	for _, l := range lines {
		if l.Cont && len(out) > 0 {
			out[len(out)-1].Text += " " + l.Text
			continue
		}
		out = append(out, l)
	}
	return out
}

// plainLines returns each line of a file no parser reads, or none when the file reads as code or data.
// It reads as text when two in three of its lines are made of plain words.
func plainLines(text string) []Line {
	out := split(text, func(i int) int { return i + 1 })
	worded := 0
	for _, line := range out {
		if Wordy(line.Text) {
			worded++
		}
	}
	if worded*3 < len(out)*2 {
		return nil
	}
	return out
}

// copyLine builds the Line of one line of copy, without its bullet; ok is false for a line with no word.
func copyLine(num int, raw string) (Line, bool) {
	text := strings.TrimSpace(raw)
	if !hasWordRune(text) {
		return Line{}, false
	}
	indent := len(raw) - len(strings.TrimLeft(raw, " \t"))
	if m := bullet.FindStringSubmatch(text); m != nil {
		return Line{Num: num, Text: m[1], Item: true, Indent: indent}, true
	}
	return Line{Num: num, Text: text, Indent: indent}, true
}

// valueLines returns the lines of one extracted value that sits on line num, where each line break starts a new line of copy.
func valueLines(num int, value string) []Line {
	return values(split(value, func(int) int { return num }))
}

// values marks each of lines as a value a parser found, and returns lines.
func values(lines []Line) []Line {
	for i := range lines {
		lines[i].Value = true
	}
	return lines
}

// split returns the lines of copy in one value, the i-th raw line on line numOf(i).
// The first line starts the value, a line after one with no word opens a paragraph, and headings are marked.
func split(value string, numOf func(i int) int) []Line {
	var out []Line
	gap := true
	for i, raw := range strings.Split(value, "\n") {
		line, ok := copyLine(numOf(i), raw)
		if !ok {
			gap = true
			continue
		}
		line.Gap, line.Start, gap = gap, len(out) == 0, false
		out = append(out, line)
	}
	return headings(out)
}

// stop is the mark that closes a sentence or a clause, before any closing quote or bracket.
var stop = regexp.MustCompile(`[.!?…,;]["'”’)\]]*$`)

// headings marks each line that heads copy as a heading, and returns lines.
func headings(lines []Line) []Line {
	for i := range lines {
		lines[i].Heading = lines[i].Heading || heads(lines, i)
	}
	return lines
}

// heads reports whether line i stands alone and comes before a paragraph or a list of the same value.
func heads(lines []Line, i int) bool {
	if !alone(lines[i]) || i+1 == len(lines) {
		return false
	}
	next := lines[i+1]
	return !next.Start && (next.Gap || next.Item)
}

// alone reports a line that could head copy: no list item, after a gap, and with no closing stop.
func alone(l Line) bool {
	return !l.Item && l.Gap && !stop.MatchString(l.Text)
}
