package main

import (
	"html"
	"regexp"
	"strings"

	"github.com/may-journal/fitness-checks/internal/textfile"
	"github.com/may-journal/fitness-runner/go/pkg/mdx"
)

// htmlComment is a comment a reader of the rendered page never sees.
var htmlComment = regexp.MustCompile(`(?s)<!--.*?-->`)

// What a Markdown line holds that is no prose, each masked before the line is judged.
var (
	quoteMarks = regexp.MustCompile(`^(>\s?)+`)
	masks      = []*regexp.Regexp{
		// A code span, a link target and a link definition.
		regexp.MustCompile("`+[^`]+`+"),
		regexp.MustCompile(`\]\([^)]*\)`),
		regexp.MustCompile(`^\s*\[[^\]]+\]:\s*\S+`),
		// An HTML tag, an address, a path and a punycode host.
		regexp.MustCompile(`</?[A-Za-z][^>]*>`),
		regexp.MustCompile(`https?://\S+`),
		regexp.MustCompile(`\S*/\S*`),
		regexp.MustCompile(`\bxn--\S+`),
	}
)

// markdownLines returns the prose lines of a Markdown file, numbered as the file numbers them.
// Front matter, code, HTML comments, addresses, rules and table rules are left out.
func markdownLines(text string) []textfile.Line {
	var kept []string
	for _, l := range mdx.NonFencedLines(blankFrontMatter(text)) {
		kept = append(kept, l.Text)
	}
	shown := htmlComment.ReplaceAllStringFunc(strings.Join(kept, "\n"), keepBreaks)
	var out []textfile.Line
	block := indented{}
	for i, line := range strings.Split(shown, "\n") {
		code := block.holds(line)
		if prose := proseOf(line); prose != "" && !code {
			out = append(out, textfile.Line{Num: i + 1, Text: prose})
		}
	}
	return out
}

// indented follows the lines of a Markdown file to tell an indented code block.
type indented struct {
	// open says the line before was blank or part of the block.
	open bool
}

// codeIndent opens a line of an indented code block: four spaces or a tab, then no list marker.
var codeIndent = regexp.MustCompile(`^(?: {4}|\t)\s*(?:[^\s\-*+\d]|\d+[^\d.)])`)

// holds reports whether line is part of an indented code block, which starts after a blank line.
func (b *indented) holds(line string) bool {
	code := b.open && codeIndent.MatchString(line)
	b.open = code || strings.TrimSpace(line) == ""
	return code
}

// blankFrontMatter empties the lines of a leading front matter block, keeping their count.
func blankFrontMatter(text string) string {
	lines := strings.Split(text, "\n")
	if strings.TrimRight(lines[0], "\r") != "---" {
		return text
	}
	for i := 1; i < len(lines); i++ {
		if strings.TrimRight(lines[i], "\r") == "---" {
			return strings.Repeat("\n", i+1) + strings.Join(lines[i+1:], "\n")
		}
	}
	return text
}

// keepBreaks blanks a span of text to its line breaks, so later lines keep their numbers.
func keepBreaks(span string) string {
	return strings.Repeat("\n", strings.Count(span, "\n"))
}

// proseOf returns the prose of one Markdown line as a reader sees it, or "" for a rule or a table rule.
// It drops the line's marker, masks what is no prose and turns each entity into its character.
func proseOf(line string) string {
	t := quoteMarks.ReplaceAllString(strings.TrimSpace(line), "")
	if mdx.DashOnly(t) || mdx.IsTableSeparator(t) {
		return ""
	}
	if item, ok := mdx.ListItem(t); ok {
		t = item
	}
	for _, mask := range masks {
		t = mask.ReplaceAllString(t, " code ")
	}
	return html.UnescapeString(t)
}
