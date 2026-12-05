package main

import (
	"strings"

	"github.com/may-journal/fitness-checks/internal/textfile"
	"github.com/may-journal/fitness-runner/go/pkg/comments"
	"github.com/may-journal/fitness-runner/go/pkg/lang"
	"github.com/may-journal/fitness-runner/go/pkg/lang/langs"
)

// glyphLines returns each line of a source file that holds one of glyphs outside its comments, which are no copy.
// A test gives none, since its strings are fixtures.
func glyphLines(f textfile.File, glyphs []dash) []textfile.Line {
	if len(glyphs) == 0 || !f.Code() || isTest(f.Rel) {
		return nil
	}
	var out []textfile.Line
	view := string(comments.CodeView(f.Rel, []byte(f.Text)))
	for i, line := range strings.Split(view, "\n") {
		if hasGlyph(line, glyphs) {
			out = append(out, textfile.Line{Num: i + 1, Text: strings.TrimSpace(line)})
		}
	}
	return out
}

// hasGlyph reports a line that holds one of glyphs, which code holds only inside a string literal.
func hasGlyph(line string, glyphs []dash) bool {
	for _, d := range glyphs {
		if d.find.MatchString(line) {
			return true
		}
	}
	return false
}

// isTest reports a source file that a language builds or runs only for tests.
func isTest(rel string) bool {
	return lang.IsTestFile(langs.All, rel) || lang.IsTestSource(langs.All, rel)
}
