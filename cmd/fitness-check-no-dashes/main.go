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
// Markdown prose and the copy of other files meet every kind, and source code only the glyphs.
func copyLines(f textfile.File) ([]textfile.Line, []dash) {
	if f.Markdown() {
		return markdownLines(f.Text), dashes
	}
	if lines := textfile.Lines(f); len(lines) > 0 {
		return lines, dashes
	}
	return glyphLines(f), glyphs
}

// dash is one kind of dash the check fails: what finds it, its name in a message, and what to write instead.
type dash struct {
	find      *regexp.Regexp
	name, fix string
}

// The parts of a hyphen used as a dash: the spaces around it, and what it stands between.
// A pipe, another hyphen or an arrow head beside it marks a table, a flag or an arrow.
const (
	space  = `[\s\x{00A0}\x{2009}\x{202F}]`
	before = `[^\s\x{00A0}\x{2009}\x{202F}|\-]`
	after  = `[^\s\x{00A0}\x{2009}\x{202F}|\->]`
	spaced = before + space + `+-{1,3}(?:` + space + `+` + after + `|$)`
	// doubled is a double hyphen that joins two words, or that ends one.
	doubled = `[\p{L}\p{N}]{2,}--[\p{L}\p{N}]{2,}|[\p{L}\p{N}]-{2,3}` + space
)

// The fix each kind of dash names.
const (
	rewrite = "write a comma, a colon or a period instead"
	respell = `write "to" or a hyphen with no space instead`
)

// The kinds of dash, each with the glyphs that look like it, and the lists a line is judged by.
var (
	emDash = dash{regexp.MustCompile(`[\x{2014}\x{2015}\x{2E3A}\x{2E3B}]`), "an em dash", rewrite}
	enDash = dash{regexp.MustCompile(`[\x{2012}\x{2013}]`), "an en dash", respell}
	hyphen = dash{regexp.MustCompile(spaced + `|` + doubled), "a hyphen used as a dash", rewrite}
	// lone is a single hyphen between spaces, the one form judged in a parsed value.
	lone = dash{regexp.MustCompile(before + space + `+-` + space + `+` + after), hyphen.name, rewrite}

	glyphs = []dash{emDash, enDash}
	dashes = []dash{emDash, enDash, hyphen}
	values = []dash{emDash, enDash, lone}
)

// fileErrors reports each kind of dash once for each line that holds it.
func fileErrors(rel string, lines []textfile.Line, kinds []dash) []string {
	var errs []string
	for _, l := range lines {
		for _, d := range kindsOf(l, kinds) {
			if at := d.find.FindStringIndex(l.Text); at != nil {
				errs = append(errs, fmt.Sprintf("%s:%d: %s; %s: %q", rel, l.Num, d.name, d.fix, around(l.Text, at[0])))
			}
		}
	}
	return errs
}

// kindsOf narrows kinds for a parsed value, which may hold a command or a formula.
// Only a lone hyphen is judged there, and only when the value is made of plain words.
func kindsOf(l textfile.Line, kinds []dash) []dash {
	switch {
	case !l.Value:
		return kinds
	case textfile.Wordy(l.Text):
		return values
	}
	return glyphs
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
