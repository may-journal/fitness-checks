package main

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-checks/internal/textfile"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

func main() {
	program.Main(docSource, checkkit.Check{
		Describe: checkkit.Describe{
			Name:    "no-dashes",
			Scope:   checkkit.ScopeFiles,
			Exclude: textfile.Exclude(),
		},
		Run: run,
	})
}

// run judges the copy of every in-scope text file.
func run(root string, _ []string) (checkkit.Result, error) {
	return textfile.Scan(root, func(f textfile.File) ([]string, bool) {
		lines, kinds := copyLines(f)
		return fileErrors(f.Rel, lines, kinds), len(lines) > 0
	}), nil
}

// copyLines returns the lines of copy in f with the kinds of dash that fail there.
// Markdown prose and the copy a parser finds meet every kind, and source code only the two glyphs.
func copyLines(f textfile.File) ([]textfile.Line, []dash) {
	if f.Markdown() {
		return markdownLines(f.Text), dashes
	}
	if lines := textfile.Lines(f); len(lines) > 0 {
		return lines, dashes
	}
	return glyphLines(f), dashes[:glyphs]
}

// dash is one kind of dash the check fails: what finds it, its name in a message, and what to write instead.
type dash struct {
	find      *regexp.Regexp
	name, fix string
}

// between is what a hyphen used as a dash stands between: the end of one word and the start of the next.
const (
	wordEnd   = `[\p{L}\p{N})\]"'\x{201D}\x{2019}.,!?:;%]`
	wordStart = `["'\x{201C}\x{2018}(\[]?[\p{L}\p{N}]`
)

// dashes lists the three kinds in the order a line reports them, the glyphs first.
// A hyphen is a dash with a space on both sides, or doubled between two words.
var dashes = []dash{
	{regexp.MustCompile(`\x{2014}`), "an em dash", "write a comma, a colon or a period instead"},
	{regexp.MustCompile(`\x{2013}`), "an en dash", `write "to" or a hyphen with no space instead`},
	{regexp.MustCompile(wordEnd + `\s+-{1,3}\s+` + wordStart + `|\p{L}{2,}--\p{L}{2,}`), "a hyphen used as a dash", "write a comma, a colon or a period instead"},
}

// glyphs counts the kinds of dash that are a character of their own.
const glyphs = 2

// fileErrors reports each of kinds once for each line that holds it.
func fileErrors(rel string, lines []textfile.Line, kinds []dash) []string {
	var errs []string
	for _, l := range lines {
		for _, d := range kinds {
			if at := d.find.FindStringIndex(l.Text); at != nil {
				errs = append(errs, fmt.Sprintf("%s:%d: %s; %s: %q", rel, l.Num, d.name, d.fix, around(l.Text, at[0])))
			}
		}
	}
	return errs
}

// reach is how many characters of a line a message shows on each side of a dash.
const reach = 30

// around returns the part of text within reach of byte at, with an ellipsis where it is cut.
func around(text string, at int) string {
	before, after := []rune(text[:at]), []rune(text[at:])
	lead, tail := "", ""
	if len(before) > reach {
		before, lead = before[len(before)-reach:], "…"
	}
	if len(after) > reach {
		after, tail = after[:reach], "…"
	}
	return lead + strings.TrimSpace(string(before)+string(after)) + tail
}
