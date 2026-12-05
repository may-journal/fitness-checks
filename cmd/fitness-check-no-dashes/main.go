package main

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/may-journal/fitness-checks/internal/config"
	"github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-checks/internal/textfile"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

func main() {
	program.Configured(docSource, config.Keys(defaults, configSource), checkkit.Check{
		Describe: checkkit.Describe{
			Name:    "no-dashes",
			Scope:   checkkit.ScopeFiles,
			Exclude: textfile.Exclude(),
		},
		Run: run,
	})
}

// run judges the copy of every in-scope text file for the characters the repo chose.
// A config it cannot read fails the run, so a typo never passes every dash.
func run(root string, _ []string) (checkkit.Result, error) {
	var c fileConfig
	err := config.Read(root, &c)
	r, bad := chosen(c.NoDashes.Characters)
	if err = cmp.Or(err, bad); err != nil {
		return checkkit.Result{Errors: []string{err.Error()}}, nil
	}
	return textfile.Scan(root, func(f textfile.File) ([]string, bool) {
		lines, kinds := r.copyLines(f)
		return r.fileErrors(f.Rel, lines, kinds), len(lines) > 0
	}), nil
}

// copyLines returns the lines of copy in f with the kinds of dash that fail there.
// Markdown prose and the copy of other files meet every kind, and source code only the glyphs.
func (r rules) copyLines(f textfile.File) ([]textfile.Line, []dash) {
	if f.Markdown() {
		return markdownLines(f.Text), r.dashes
	}
	if lines := textfile.Lines(f); len(lines) > 0 {
		return lines, r.dashes
	}
	if len(r.glyphs) == 0 {
		return nil, nil
	}
	return glyphLines(f, r.glyphs), r.glyphs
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

// The kinds of dash, each with the glyphs that look like it.
var (
	emDash = dash{regexp.MustCompile(`[\x{2014}\x{2015}\x{2E3A}\x{2E3B}]`), "an em dash", rewrite}
	enDash = dash{regexp.MustCompile(`[\x{2012}\x{2013}]`), "an en dash", respell}
	hyphen = dash{regexp.MustCompile(spaced + `|` + doubled), "a hyphen used as a dash", rewrite}
	// lone is a single hyphen between spaces, the one form judged in a parsed value.
	lone = dash{regexp.MustCompile(before + space + `+-` + space + `+` + after), hyphen.name, rewrite}
)

// rules are the lists a line is judged by, built from the characters a repo chose.
type rules struct {
	// dashes meet prose and plain copy, values a parsed value of plain words, and glyphs code or any other value.
	dashes, values, glyphs []dash
}

// codePoint is a character written as its code point, such as U+2014.
var codePoint = regexp.MustCompile(`^[Uu]\+([0-9A-Fa-f]{4,6})$`)

// chosen builds the rules for the characters listed in config, or for the default when the list is empty.
func chosen(chars []string) (rules, error) {
	if len(chars) == 0 {
		chars = defaults.NoDashes.Characters
	}
	var r rules
	for _, c := range chars {
		ch, err := parseChar(c)
		if err != nil {
			return rules{}, err
		}
		r.add(kindOf(ch))
	}
	return r, nil
}

// add puts kind d on each list once, judging a parsed value for a lone hyphen in place of the hyphen rule.
func (r *rules) add(d dash) {
	if slices.ContainsFunc(r.dashes, func(o dash) bool { return o.name == d.name }) {
		return
	}
	r.dashes = append(r.dashes, d)
	if d.name == hyphen.name {
		r.values = append(r.values, lone)
		return
	}
	r.values = append(r.values, d)
	r.glyphs = append(r.glyphs, d)
}

// parseChar reads one entry of noDashes.characters: a code point or a single character.
func parseChar(c string) (rune, error) {
	if m := codePoint.FindStringSubmatch(c); m != nil {
		if n, err := strconv.ParseUint(m[1], 16, 32); err == nil && utf8.ValidRune(rune(n)) {
			return rune(n), nil
		}
	} else if runes := []rune(c); len(runes) == 1 {
		return runes[0], nil
	}
	return 0, fmt.Errorf("%s: noDashes.characters: %q is neither one character nor a code point such as U+2014", config.FileName, c)
}

// kindOf returns the kind of dash a chosen character stands for, or a kind that finds just that character.
func kindOf(ch rune) dash {
	s := string(ch)
	switch {
	case ch == '-':
		return hyphen
	case emDash.find.MatchString(s):
		return emDash
	case enDash.find.MatchString(s):
		return enDash
	}
	return dash{regexp.MustCompile(regexp.QuoteMeta(s)), fmt.Sprintf("the character %s (U+%04X)", s, ch), "write it another way"}
}

// fileErrors reports each kind of dash once for each line that holds it.
func (r rules) fileErrors(rel string, lines []textfile.Line, kinds []dash) []string {
	var errs []string
	for _, l := range lines {
		for _, d := range r.kindsOf(l, kinds) {
			if at := d.find.FindStringIndex(l.Text); at != nil {
				errs = append(errs, fmt.Sprintf("%s:%d: %s; %s: %q", rel, l.Num, d.name, d.fix, around(l.Text, at[0])))
			}
		}
	}
	return errs
}

// kindsOf narrows kinds for a parsed value, which may hold a command or a formula.
// Only a lone hyphen is judged there, and only when the value is made of plain words.
func (r rules) kindsOf(l textfile.Line, kinds []dash) []dash {
	switch {
	case !l.Value:
		return kinds
	case textfile.Wordy(l.Text):
		return r.values
	}
	return r.glyphs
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
