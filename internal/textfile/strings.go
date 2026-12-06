package textfile

import (
	"regexp"
	"strings"
)

// What a `.strings` file holds: comments, which are blanked first, and entries.
var (
	// stringsComment is a block comment over any lines, or a line comment up to its line break.
	stringsComment = regexp.MustCompile(`/\*(?s:.*?)\*/|(?m)^[ \t]*//[^\n]*`)
	// stringsEntry is one `key = "value";` entry, whose value in group 1 may run over lines.
	stringsEntry = regexp.MustCompile(`(?m)^\s*(?:"(?:[^"\\]|\\.)*"|[\w.-]+)\s*=\s*"((?:[^"\\]|\\.)*)"\s*;`)
)

// unescape turns the escapes of a `.strings` value into the characters they stand for, in one pass.
var unescape = strings.NewReplacer(`\\`, `\`, `\n`, "\n", `\"`, `"`, `\t`, " ")

// stringsLines returns the values of a `.strings` file, leaving out its keys and comments.
// A value sits on the line it opens on.
func stringsLines(text string) []Line {
	text = stringsComment.ReplaceAllStringFunc(text, breaksOf)
	starts := startsOf(text)
	var out []Line
	for _, m := range stringsEntry.FindAllStringSubmatchIndex(text, -1) {
		out = append(out, valueLines(starts.line(int64(m[2])), unescape.Replace(text[m[2]:m[3]]))...)
	}
	return out
}

// breaksOf blanks a span of text to its line breaks, so later lines keep their numbers.
func breaksOf(span string) string {
	return strings.Repeat("\n", strings.Count(span, "\n"))
}
