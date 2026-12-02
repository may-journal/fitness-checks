package main

import (
	"regexp"
	"strings"

	"github.com/may-journal/fitness-checks/internal/textfile"
	"github.com/may-journal/fitness-runner/go/pkg/mdx"
)

// What a Markdown line holds that is no prose, each masked before the line is judged.
var (
	htmlComment = regexp.MustCompile(`(?s)<!--.*?-->`)
	codeSpan    = regexp.MustCompile("`+[^`]+`+")
	linkTarget  = regexp.MustCompile(`\]\([^)]*\)`)
	address     = regexp.MustCompile(`https?://\S+`)
	htmlTag     = regexp.MustCompile(`<[^>]+>`)
	quoteMarks  = regexp.MustCompile(`^(>\s?)+`)
)

// markdownLines returns the prose lines of a Markdown file, numbered as the file numbers them.
// Front matter, HTML comments, fenced code, code spans, addresses, rules and table rules are left out.
func markdownLines(text string) []textfile.Line {
	text = htmlComment.ReplaceAllStringFunc(blankFrontMatter(text), keepBreaks)
	var out []textfile.Line
	for _, l := range mdx.NonFencedLines(text) {
		if prose := proseOf(l.Text); prose != "" {
			out = append(out, textfile.Line{Num: l.Num, Text: prose})
		}
	}
	return out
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

// proseOf returns the prose of one Markdown line without its marker, or "" for a rule or a table rule.
func proseOf(line string) string {
	t := quoteMarks.ReplaceAllString(strings.TrimSpace(line), "")
	if mdx.DashOnly(t) || mdx.IsTableSeparator(t) {
		return ""
	}
	if item, ok := mdx.ListItem(t); ok {
		t = item
	}
	for _, mask := range []*regexp.Regexp{codeSpan, linkTarget, address, htmlTag} {
		t = mask.ReplaceAllString(t, " code ")
	}
	return t
}
