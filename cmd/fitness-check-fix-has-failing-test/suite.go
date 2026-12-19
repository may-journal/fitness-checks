package main

import (
	"maps"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/may-journal/fitness-checks/internal/git"
	"github.com/may-journal/fitness-checks/internal/requirement"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
	"github.com/may-journal/fitness-runner/go/pkg/lang"
	"github.com/may-journal/fitness-runner/go/pkg/lang/langs"
)

// suiteTests lists the requirement tests outside Go whose lines the PR's
// diff touches, as the requirements check finds them. written reports
// whether the repo uses a language that check reads.
func (b *base) suiteTests() (tests []test, written bool, err error) {
	scan, err := lang.ScanTests(b.root, langs.All)
	if err != nil {
		return nil, false, err
	}
	if byFile := outsideGo(scan.Tests); len(byFile) > 0 {
		tests, err = b.touchedTests(byFile)
	}
	return tests, len(scan.Written) > 0, err
}

// outsideGo keys the requirement tests outside Go by their file. Go runs
// every test alone, so the Go tests are read on their own.
func outsideGo(tests []lang.ModuleTest) map[string][]lang.ModuleTest {
	byFile := map[string][]lang.ModuleTest{}
	for _, t := range tests {
		if t.Module != langs.Go.Name && t.ID != "" {
			byFile[t.File] = append(byFile[t.File], t)
		}
	}
	return byFile
}

// touchedTests lists the tests in byFile, keyed by file, whose lines the PR
// adds or changes.
func (b *base) touchedTests(byFile map[string][]lang.ModuleTest) ([]test, error) {
	files, err := b.diff(slices.Sorted(maps.Keys(byFile))...)
	var tests []test
	for _, f := range files {
		changed, herr := b.changedLines(f)
		if herr != nil {
			return nil, herr
		}
		for _, s := range spans(byFile[f.path]) {
			if changed(s.from, s.to) {
				tests = append(tests, test{label: s.ID, name: runnerName(s.Name), module: s.Module, file: f})
			}
		}
	}
	return tests, err
}

// span is one test and the lines it holds: from its declaration to the line
// before the next test in its file.
type span struct {
	lang.ModuleTest
	from, to int
}

// spans gives each of one file's tests its lines.
func spans(tests []lang.ModuleTest) []span {
	out := make([]span, 0, len(tests))
	for _, t := range tests {
		out = append(out, span{ModuleTest: t, from: line(t.Loc), to: math.MaxInt})
	}
	slices.SortFunc(out, func(a, b span) int { return a.from - b.from })
	for i := 1; i < len(out); i++ {
		out[i-1].to = out[i].from - 1
	}
	return out
}

// line is the line number a file:line location names.
func line(loc string) int {
	n, _ := strconv.Atoi(loc[strings.LastIndex(loc, ":")+1:])
	return n
}

// hunk reads the PR's side of one zero-context diff hunk: its first line
// and how many lines it holds.
var hunk = regexp.MustCompile(`(?m)^@@ -\S+ \+(\d+)(?:,(\d+))? @@`)

// changedLines reports which lines of the PR's copy of c differ from the
// merge base's. Every line of a file new or renamed by the PR does.
func (b *base) changedLines(c rename) (func(from, to int) bool, error) {
	if c.old != c.path || b.sourceAt(c.old) == nil {
		return func(int, int) bool { return true }, nil
	}
	out, err := git.Output(b.root, "diff", "-U0", b.merge, "--", c.path)
	var hunks [][2]int
	for _, m := range hunk.FindAllStringSubmatch(out, -1) {
		start, _ := strconv.Atoi(m[1])
		count := 1
		if m[2] != "" {
			count, _ = strconv.Atoi(m[2])
		}
		hunks = append(hunks, [2]int{start, start + max(count, 1) - 1})
	}
	return func(from, to int) bool {
		return slices.ContainsFunc(hunks, func(h [2]int) bool { return h[0] <= to && h[1] >= from })
	}, err
}

// runnerName is how a test runner prints a test: the title of a script
// test declared as test("0001.1 adds"), else its name.
func runnerName(name string) string {
	open := strings.Index(name, "(")
	if open < 0 || !strings.HasSuffix(name, ")") {
		return name
	}
	if title, err := strconv.Unquote(name[open+1 : len(name)-1]); err == nil {
		return title
	}
	return name
}

// The marks a runner prints beside a test's name, checked in this order.
var (
	failMark = regexp.MustCompile(`(?i)✘|✖|×|✗|\bnot ok\b|\bfail(ed|ure)?\b|\berror\b`)
	skipMark = regexp.MustCompile(`(?i)↓|\bskip(ped)?\b|\btodo\b`)
	passMark = regexp.MustCompile(`(?i)✓|✔|\bok\b|\bpass(ed)?\b`)
)

// runSuite runs command in dir and reads how each test ended from its
// output.
func runSuite(dir, command string, tests []test) (map[string]string, error) {
	out, err := requirement.RunTests(dir, command)
	if err != nil {
		return nil, err
	}
	ends := map[string]string{}
	for _, t := range tests {
		ends[t.key()] = endedIn(out, t.name)
	}
	return ends, nil
}

// endedIn reads how the test name ended from the lines that name it. A
// command that passes with no such line passed it, and one that fails with
// none never built or ran it.
func endedIn(out checkkit.Outcome, name string) string {
	seen := marked(out.Stdout, name)
	for _, end := range []string{failed, passed, skipped} {
		if seen[end] {
			return end
		}
	}
	if out.Code == 0 {
		return passed
	}
	return absent
}

// marked is the set of ends the output's lines that name the test mark.
func marked(output, name string) map[string]bool {
	seen := map[string]bool{}
	for _, l := range strings.Split(output, "\n") {
		if rest, ok := naming(l, name); ok {
			seen[mark(rest)] = true
		}
	}
	return seen
}

// naming reports whether line names the test as a whole word. It returns
// the line without the name, so a title's own words mark nothing.
func naming(line, name string) (string, bool) {
	for from := 0; from < len(line); {
		at := strings.Index(line[from:], name)
		if at < 0 {
			break
		}
		at += from
		if whole(line, at, at+len(name)) {
			return line[:at] + " " + line[at+len(name):], true
		}
		from = at + 1
	}
	return "", false
}

// whole reports whether line[start:end] stands alone, with no word rune
// just before or just after it.
func whole(line string, start, end int) bool {
	before, _ := utf8.DecodeLastRuneInString(line[:start])
	after, _ := utf8.DecodeRuneInString(line[end:])
	return !(start > 0 && wordRune(before)) && !(end < len(line) && wordRune(after))
}

// wordRune reports a rune that may go on a test's name.
func wordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

// mark is how the line says its test ended, or "" when it says nothing.
func mark(line string) string {
	switch {
	case failMark.MatchString(line):
		return failed
	case skipMark.MatchString(line):
		return skipped
	case passMark.MatchString(line):
		return passed
	}
	return ""
}
