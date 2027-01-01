// Command tests-stay-on fails while a test is skipped, switched off,
// commented out or excused from failing.
//
// A test run passes when its tests were left out, so only reading the code
// shows it. To retire a test, delete it.
package main

import (
	"fmt"
	"path"
	"strings"

	sharedProgram "github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-runner/go/check"
	"github.com/may-journal/fitness-runner/go/pkg/comments"
)

// Rule is the check.
var Rule = check.Check{Files: `\.(?:swift|go|java|[cm]?[jt]sx?)$`, Run: run}

func main() { sharedProgram.Main(docSource, Rule.Shared()) }

// off is one place that keeps a test from failing: a byte offset in its
// file, and what to call it.
type off struct {
	pos  int
	says string
}

const (
	switchedOff  = "switched off"
	commentedOut = "commented out"
)

// readers finds what keeps a test from failing, by a file's extension.
var readers = map[string]func(file, text string) []off{
	".swift": swift, ".go": golang, ".java": java,
	".js": script, ".jsx": script, ".mjs": script, ".cjs": script,
	".ts": script, ".tsx": script, ".mts": script, ".cts": script,
}

// run judges each file the run is scoped to.
func run(ctx *check.Context) (check.Result, error) {
	var found []check.Finding
	read := 0
	for _, file := range ctx.InScope(ctx.Files()) {
		reader := readers[path.Ext(file)]
		if reader == nil {
			continue
		}
		text, err := ctx.Read(file)
		if err != nil {
			return check.Result{}, err
		}
		read++
		found = append(found, findings(file, text, reader(file, text))...)
	}
	return check.Found(read, found...), nil
}

// findings names each test in text that cannot fail.
func findings(file, text string, offs []off) []check.Finding {
	var found []check.Finding
	for _, o := range offs {
		found = append(found, check.Finding{
			File:    file,
			Line:    strings.Count(text[:o.pos], "\n") + 1,
			Rule:    "tests-stay-on",
			Message: fmt.Sprintf("a test is %s", o.says),
			Fix:     "turn it on and make it pass, or delete it",
		})
	}
	return found
}

// split is text twice over: its code with strings and comments blanked, and
// its comments with all else blanked. Offsets stay the same in both.
func split(text string, lex comments.Lexer) (code, notes string) {
	var c, n strings.Builder
	for line := range strings.Lines(text) {
		for _, span := range lex.Line(line) {
			part, blank := line[span.From:span.To], blanked(line[span.From:span.To])
			switch span.Part {
			case comments.Code:
				c.WriteString(part)
				n.WriteString(blank)
			case comments.Literal:
				c.WriteString(blank)
				n.WriteString(blank)
			default:
				c.WriteString(blank)
				n.WriteString(part)
			}
		}
	}
	return c.String(), n.String()
}

// blanked is text as spaces, with its line breaks kept.
func blanked(text string) string {
	if body, ok := strings.CutSuffix(text, "\n"); ok {
		return strings.Repeat(" ", len(body)) + "\n"
	}
	return strings.Repeat(" ", len(text))
}
