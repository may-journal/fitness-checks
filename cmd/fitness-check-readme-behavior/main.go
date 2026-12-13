package main

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/may-journal/fitness-checks/internal/match"
	"github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
	"github.com/may-journal/fitness-runner/go/pkg/par"
	"github.com/may-journal/fitness-runner/go/pkg/walkfs"
)

func main() {
	program.Main(docSource, checkkit.Check{
		Describe: checkkit.Describe{Name: "readme-behavior", Scope: checkkit.ScopeFiles, Files: match.Base("README.md")},
		Run:      run,
	})
}

// behaviorHeading is the section that holds a README's one link.
const behaviorHeading = "## Behavior"

// lone matches a line that is one Markdown link and nothing else, with its
// target in group 1.
var lone = regexp.MustCompile(`^\[[^\]]+\]\(([^)\s]+)\)$`)

func run(root string, _ []string) (checkkit.Result, error) {
	var readmes []string
	for _, rel := range walkfs.InScope(walkfs.FilesByExt(root, "README.md")) {
		if path.Base(rel) == "README.md" {
			readmes = append(readmes, rel)
		}
	}
	// Each README is judged beside the others.
	judged := par.Map(len(readmes), 0, func(i int) verdict { return judgeFile(root, readmes[i]) })
	var errs, info []string
	files := 0
	for _, v := range judged {
		if v.read {
			files++
		}
		errs, info = append(errs, v.errs...), append(info, v.info...)
	}
	return checkkit.Result{Ok: len(errs) == 0, Errors: append([]string{}, errs...), FilesChecked: files, Info: info}, nil
}

// verdict is what one README earned: whether it was read, its errors and
// the notes about what could not be judged.
type verdict struct {
	read       bool
	errs, info []string
}

// judgeFile reads and judges the README at rel.
func judgeFile(root, rel string) verdict {
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		return verdict{info: []string{walkfs.Unreadable(rel, err)}}
	}
	return verdict{read: true, errs: judge(root, rel, string(raw))}
}

// judge lists the errors of one README.
func judge(root, rel, text string) []string {
	lines := strings.Split(text, "\n")
	return append(behaviorErrors(root, rel, lines), stepErrors(rel, lines)...)
}

// section is a heading's line number, counted from 1, and the lines under it
// up to the next level 2 heading. It is 0 when the README has no such heading.
func section(lines []string, heading string) (int, []string) {
	for i, line := range lines {
		if strings.TrimRight(line, " \t\r") == heading {
			return i + 1, until(lines[i+1:])
		}
	}
	return 0, nil
}

// until is the lines before the first level 2 heading.
func until(lines []string) []string {
	for i, line := range lines {
		if strings.HasPrefix(line, "## ") {
			return lines[:i]
		}
	}
	return lines
}

// behaviorErrors judges the Behavior section: one link to the README's own
// requirements and nothing else.
func behaviorErrors(root, rel string, lines []string) []string {
	at, body := section(lines, behaviorHeading)
	if at == 0 {
		return nil
	}
	texts := textLines(body)
	if len(texts) == 0 {
		return []string{fmt.Sprintf("%s:%d: the Behavior section holds no link to this folder's docs/requirements", rel, at)}
	}
	if len(texts) > 1 {
		return []string{fmt.Sprintf("%s:%d: the Behavior section holds more than its one link", rel, at+1+texts[1])}
	}
	return linkErrors(root, rel, at+1+texts[0], strings.TrimSpace(body[texts[0]]))
}

// textLines lists the positions of the lines of body that hold text.
func textLines(body []string) []int {
	var texts []int
	for i, line := range body {
		if strings.TrimSpace(line) != "" {
			texts = append(texts, i)
		}
	}
	return texts
}

// linkErrors judges the one line of the Behavior section, at line number n.
func linkErrors(root, rel string, n int, line string) []string {
	m := lone.FindStringSubmatch(line)
	if m == nil {
		return []string{fmt.Sprintf("%s:%d: the Behavior section holds more than one Markdown link and nothing else", rel, n)}
	}
	target, _, _ := strings.Cut(m[1], "#")
	dir := path.Dir(rel)
	joined := path.Join(dir, target)
	own := path.Join(dir, "docs", "requirements")
	if joined != own && !strings.HasPrefix(joined, own+"/") {
		return []string{fmt.Sprintf("%s:%d: the link %s is not this folder's docs/requirements or a doc in it", rel, n, m[1])}
	}
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(joined))); err != nil {
		return []string{fmt.Sprintf("%s:%d: the link %s names nothing that exists", rel, n, m[1])}
	}
	return nil
}

// stepItem matches a list item, bulleted or numbered, that opens with a Gherkin
// keyword in any case, with the keyword in group 1.
var stepItem = regexp.MustCompile(`(?i)^\s*(?:[-*+]|\d+[.)])\s+(given|when|then)\b`)

// fenceOf is the run of three or more backticks or tildes that makes line a
// code fence, or "" when line is no fence.
func fenceOf(line string) string {
	t := strings.TrimSpace(line)
	for _, mark := range []string{"`", "~"} {
		if run := t[:len(t)-len(strings.TrimLeft(t, mark))]; len(run) >= 3 {
			return run
		}
	}
	return ""
}

// fenceState is the fence open after line, given the fence open before it,
// and whether line is a fence. A fence closes on the same character at least
// as long as its opening.
func fenceState(open, line string) (string, bool) {
	f := fenceOf(line)
	switch {
	case f == "":
		return open, false
	case open == "":
		return f, true
	case f[0] == open[0] && len(f) >= len(open):
		return "", true
	}
	return open, false
}

// stepErrors fails each GIVEN, WHEN or THEN list item outside a code fence. A
// README keeps its requirements in docs/requirements, so such an item hides
// them where no check reads them.
func stepErrors(rel string, lines []string) []string {
	var errs []string
	open := ""
	for i, line := range lines {
		var fence bool
		if open, fence = fenceState(open, line); fence {
			continue
		}
		if m := stepItem.FindStringSubmatch(line); open == "" && m != nil {
			errs = append(errs, fmt.Sprintf("%s:%d: the README holds a %s step; move it to this folder's docs/requirements as a numbered acceptance", rel, i+1, strings.ToUpper(m[1])))
		}
	}
	return errs
}
