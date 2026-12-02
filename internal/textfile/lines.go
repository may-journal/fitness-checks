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
	".csv":     func(text string) ([]Line, bool) { return cellLines(text, ',') },
	".tsv":     func(text string) ([]Line, bool) { return cellLines(text, '\t') },
	".yml":     yamlLines,
	".yaml":    yamlLines,
}

// The first characters that tell a format by content: JSON opens with a bracket, and markup with a tag or declaration.
var (
	jsonLead   = regexp.MustCompile(`^\s*[{\[]`)
	markupLead = regexp.MustCompile(`^\s*<[A-Za-z!?]`)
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
	var out []Line
	worded := 0
	for i, raw := range strings.Split(text, "\n") {
		if line, ok := copyLine(i+1, raw); ok {
			out = append(out, line)
			if wordy(line.Text) {
				worded++
			}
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
	if m := bullet.FindStringSubmatch(text); m != nil {
		return Line{Num: num, Text: m[1], Item: true}, true
	}
	return Line{Num: num, Text: text}, true
}

// valueLines returns the lines of one extracted value that sits on line num, where each line break starts a new line of copy.
func valueLines(num int, value string) []Line {
	var out []Line
	for _, raw := range strings.Split(value, "\n") {
		if line, ok := copyLine(num, raw); ok {
			out = append(out, line)
		}
	}
	return out
}

// stringsEntry is one `"key" = "value";` line of a `.strings` file, its value in group 1.
var stringsEntry = regexp.MustCompile(`^\s*"(?:[^"\\]|\\.)*"\s*=\s*"((?:[^"\\]|\\.)*)"\s*;`)

// stringsLines returns the values of a `.strings` file, leaving out its keys and comments.
func stringsLines(text string) []Line {
	var out []Line
	for i, raw := range strings.Split(text, "\n") {
		if m := stringsEntry.FindStringSubmatch(raw); m != nil {
			out = append(out, valueLines(i+1, strings.ReplaceAll(m[1], `\n`, "\n"))...)
		}
	}
	return out
}
