package main

import (
	"bytes"
	"slices"
	"strings"

	"github.com/may-journal/fitness-checks/internal/textfile"
	"github.com/may-journal/fitness-runner/go/pkg/comments"
	"github.com/may-journal/fitness-runner/go/pkg/lang"
	"github.com/may-journal/fitness-runner/go/pkg/lang/langs"
)

// glyphLines returns each line of a source file that holds one of glyphs outside its comments, which are no copy.
// A test gives none, since its strings are fixtures.
func glyphLines(f textfile.File, glyphs []kind) []textfile.Line {
	if !copyCode(f, glyphs) {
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

// copyCode reports a source file outside tests that holds the lead byte of one of glyphs.
func copyCode(f textfile.File, glyphs []kind) bool {
	return holdsLead(f.Text, glyphs) && f.Code() && !isTest(f.Rel)
}

// hasGlyph reports a line that holds one of glyphs, which code holds only inside a string literal.
func hasGlyph(line string, glyphs []kind) bool {
	for _, k := range glyphs {
		if k.index(line) != nil {
			return true
		}
	}
	return false
}

// holdsLead reports text that holds the lead byte of one of glyphs, as any line with a glyph does.
func holdsLead(text string, glyphs []kind) bool {
	return slices.ContainsFunc(glyphs, func(k kind) bool { return strings.IndexByte(text, k.lead) >= 0 })
}

// codeFree reports a code view that holds none of the glyphs, in which no line of code fails.
func (r rules) codeFree(view []byte) bool {
	return !slices.ContainsFunc(r.glyphs, func(k kind) bool { return bytes.IndexByte(view, k.lead) >= 0 })
}

// isTest reports a source file that a language builds or runs only for tests.
func isTest(rel string) bool {
	return lang.IsTestFile(langs.All, rel) || lang.IsTestSource(langs.All, rel)
}
