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
			Name:    "no-certain-characters",
			Scope:   checkkit.ScopeFiles,
			Exclude: textfile.Exclude(),
		},
		Run: run,
	})
}

// run judges the copy of every in-scope text file for the characters the repo chose.
// A config it cannot read fails the run, so a typo never passes every character.
func run(root string, _ []string) (checkkit.Result, error) {
	var c fileConfig
	err := config.Read(root, &c)
	r, bad := chosen(c.NoCertainCharacters.Characters)
	if err = cmp.Or(err, bad); err != nil {
		return checkkit.Result{Errors: []string{err.Error()}}, nil
	}
	return textfile.ScanCode(root, r.codeFree, func(f textfile.File) ([]string, bool) {
		lines, kinds := r.copyLines(f)
		return r.fileErrors(f.Rel, lines, kinds), len(lines) > 0
	}), nil
}

// copyLines returns the lines of copy in f with the kinds of character that fail there.
// Markdown prose and the copy of other files meet every kind, and source code only the glyphs.
func (r rules) copyLines(f textfile.File) ([]textfile.Line, []kind) {
	if f.Markdown() {
		return markdownLines(f.Text), r.copy
	}
	if lines := textfile.Lines(f); len(lines) > 0 {
		return lines, r.copy
	}
	if len(r.glyphs) == 0 {
		return nil, nil
	}
	return glyphLines(f, r.glyphs), r.glyphs
}

// kind is one kind of character the check fails: what finds it, and what to write instead.
// A kind with no name names each character it finds; the hyphen kinds name its use.
type kind struct {
	find      *regexp.Regexp
	name, fix string
	// lead is a byte every match holds, so text without it is never searched.
	lead byte
}

// index returns where k first sits in text, or nil.
func (k kind) index(text string) []int {
	if strings.IndexByte(text, k.lead) < 0 {
		return nil
	}
	return k.find.FindStringIndex(text)
}

// glyphLead is the first byte in UTF-8 of every glyph that looks like an em dash or an en dash.
const glyphLead = 0xE2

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

// The fix each kind names.
const (
	rewrite = "write a comma, a colon or a period instead"
	respell = `write "to" or a hyphen with no space instead`
	reword  = "write it another way"
	// asDash names a hyphen that stands where a dash would.
	asDash = "a hyphen used as a dash"
)

// The kinds with rules of their own, each with the glyphs that look like its character.
var (
	emDash = kind{find: regexp.MustCompile(`[\x{2014}\x{2015}\x{2E3A}\x{2E3B}]`), fix: rewrite, lead: glyphLead}
	enDash = kind{find: regexp.MustCompile(`[\x{2012}\x{2013}]`), fix: respell, lead: glyphLead}
	hyphen = kind{regexp.MustCompile(spaced + `|` + doubled), asDash, rewrite, '-'}
	// lone is a single hyphen between spaces, the one form judged in a parsed value.
	lone = kind{regexp.MustCompile(before + space + `+-` + space + `+` + after), asDash, rewrite, '-'}
)

// names are the characters a message calls by name; any other is shown with its code point.
var names = map[rune]string{
	0x2012: "a figure dash",
	0x2013: "an en dash",
	0x2014: "an em dash",
	0x2015: "a horizontal bar",
	0x2E3A: "a two-em dash",
	0x2E3B: "a three-em dash",
}

// rules are the lists a line is judged by, built from the characters a repo chose.
type rules struct {
	// copy meets prose and plain copy, values a parsed value of plain words, and glyphs code or any other value.
	copy, values, glyphs []kind
}

// codePoint is a character written as its code point, such as U+2014.
var codePoint = regexp.MustCompile(`^[Uu]\+([0-9A-Fa-f]{4,6})$`)

// chosen builds the rules for the characters listed in config, or for the default when the list is empty.
func chosen(chars []string) (rules, error) {
	if len(chars) == 0 {
		chars = defaults.NoCertainCharacters.Characters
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

// add puts kind k on each list once, judging a parsed value for a lone hyphen in place of the hyphen rule.
func (r *rules) add(k kind) {
	if slices.ContainsFunc(r.copy, func(o kind) bool { return o.find.String() == k.find.String() }) {
		return
	}
	r.copy = append(r.copy, k)
	if k.name == asDash {
		r.values = append(r.values, lone)
		return
	}
	r.values = append(r.values, k)
	r.glyphs = append(r.glyphs, k)
}

// parseChar reads one entry of noCertainCharacters.characters: a code point or a single character.
func parseChar(c string) (rune, error) {
	if m := codePoint.FindStringSubmatch(c); m != nil {
		if n, err := strconv.ParseUint(m[1], 16, 32); err == nil && utf8.ValidRune(rune(n)) {
			return rune(n), nil
		}
	} else if runes := []rune(c); len(runes) == 1 {
		return runes[0], nil
	}
	return 0, fmt.Errorf("%s: noCertainCharacters.characters: %q is neither one character nor a code point such as U+2014", config.FileName, c)
}

// kindOf returns the kind a chosen character falls under, or a kind that finds just that character.
func kindOf(ch rune) kind {
	s := string(ch)
	switch {
	case ch == '-':
		return hyphen
	case emDash.find.MatchString(s):
		return emDash
	case enDash.find.MatchString(s):
		return enDash
	}
	return kind{find: regexp.MustCompile(regexp.QuoteMeta(s)), fix: reword, lead: s[0]}
}

// named returns what a message calls the match that starts found: the kind's name, or the character itself.
func (k kind) named(found string) string {
	if k.name != "" {
		return k.name
	}
	ch, _ := utf8.DecodeRuneInString(found)
	if name, ok := names[ch]; ok {
		return name
	}
	return fmt.Sprintf("the character %c (U+%04X)", ch, ch)
}

// fileErrors reports each kind once for each line that holds it, naming the character found.
func (r rules) fileErrors(rel string, lines []textfile.Line, kinds []kind) []string {
	var errs []string
	for _, l := range lines {
		for _, k := range r.kindsOf(l, kinds) {
			if at := k.index(l.Text); at != nil {
				errs = append(errs, fmt.Sprintf("%s:%d: %s; %s: %q", rel, l.Num, k.named(l.Text[at[0]:]), k.fix, around(l.Text, at[0])))
			}
		}
	}
	return errs
}

// kindsOf narrows kinds for a parsed value, which may hold a command or a formula.
// Only a lone hyphen is judged there, and only when the value is made of plain words.
func (r rules) kindsOf(l textfile.Line, kinds []kind) []kind {
	switch {
	case !l.Value:
		return kinds
	case textfile.Wordy(l.Text):
		return r.values
	}
	return r.glyphs
}

// reach is how many characters of a line a message shows on each side of the character found.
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
