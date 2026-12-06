package main

import (
	"regexp"
	"strings"

	"github.com/may-journal/fitness-checks/internal/textfile"
	"github.com/may-journal/fitness-runner/go/pkg/mdx"
)

// closed ends a paragraph of copy that already reads as a whole sentence.
var closed = regexp.MustCompile(`[.!?:;]$`)

// fileProse returns the masked prose of one text file, and whether it holds any to score.
// Markdown is read by its structure, and any other file by its paragraphs of copy.
func fileProse(f textfile.File) (string, bool) {
	if f.Markdown() {
		return mdx.Prose(f.Text), true
	}
	lines := textfile.Lines(f)
	return textfile.MaskInline(strings.Join(sentences(lines), " ")), len(lines) > 0
}

// sentences returns each paragraph of lines that reads as prose, closed as a sentence.
func sentences(lines []textfile.Line) []string {
	var out []string
	for _, p := range textfile.Paragraphs(lines) {
		if !textfile.Prose(p.Text) {
			continue
		}
		if !closed.MatchString(p.Text) {
			p.Text += "."
		}
		out = append(out, p.Text)
	}
	return out
}
