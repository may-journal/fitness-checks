package main

import (
	"regexp"
	"strings"

	"github.com/may-journal/fitness-checks/internal/textfile"
	"github.com/may-journal/fitness-runner/go/pkg/comments"
	"github.com/may-journal/fitness-runner/go/pkg/lang"
	"github.com/may-journal/fitness-runner/go/pkg/lang/langs"
)

// glyph is an em dash or an en dash, which code holds only inside a string literal.
var glyph = regexp.MustCompile(`[\x{2013}\x{2014}]`)

// glyphLines returns each line of a source file that holds a dash glyph outside its comments, which are no copy.
// A test gives none, since its strings are fixtures.
func glyphLines(f textfile.File) []textfile.Line {
	if !f.Code() || isTest(f.Rel) {
		return nil
	}
	var out []textfile.Line
	view := string(comments.CodeView(f.Rel, []byte(f.Text)))
	for i, line := range strings.Split(view, "\n") {
		if glyph.MatchString(line) {
			out = append(out, textfile.Line{Num: i + 1, Text: strings.TrimSpace(line)})
		}
	}
	return out
}

// isTest reports a source file that a language builds or runs only for tests.
func isTest(rel string) bool {
	return lang.IsTestFile(langs.All, rel) || lang.IsTestSource(langs.All, rel)
}
