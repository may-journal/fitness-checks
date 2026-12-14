package main

import (
	"regexp"
	"strings"

	"github.com/may-journal/fitness-runner/go/pkg/adr"
)

// markdownLink matches a line that is one Markdown link and nothing else,
// capturing its target.
var markdownLink = regexp.MustCompile(`^\[[^\]\n]*\]\(([^)\s]+)\)$`)

// linkedIssue is the first issue URL alone on a line, bare or as one
// Markdown link; a URL inside a sentence links none.
func linkedIssue(content string) string {
	for line := range strings.Lines(content) {
		if url := issueOnLine(strings.TrimSpace(line)); url != "" {
			return url
		}
	}
	return ""
}

// issueOnLine is the issue URL a trimmed line holds alone, bare or as the
// target of one Markdown link, or "".
func issueOnLine(line string) string {
	if m := markdownLink.FindStringSubmatch(line); m != nil {
		line = m[1]
	}
	if url := adr.FirstIssueURL(line); url == line {
		return url
	}
	return ""
}
