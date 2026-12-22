// Package findings builds each finding with a place. At puts one on its line,
// and OnFile puts one on a whole file and says why no line fits. It also maps
// a match in cut text back to where it sits in the original.
package findings

import (
	"strconv"

	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

// Problem is what a finding tells the reader, apart from its place.
type Problem struct {
	// Rule names what the check enforces, in lowercase words joined by dashes.
	Rule string
	// Message says what is wrong.
	Message string
	// Fix says what to change so the check passes, when one change does.
	Fix string
	// Column is the 1-based column on the line, or 0 when not known.
	Column int
}

// At is the finding for p at the 1-based line of file.
func At(file string, line int, p Problem) checkkit.Finding {
	return checkkit.Finding{File: file, Line: line, Column: p.Column, Rule: p.Rule, Message: p.Message, Fix: p.Fix}
}

// OnFile is the finding for p on the whole of file, or on no file when file
// is empty. The why argument tells a reader of the call why no line fits, and
// requirement 0020 fails a call that leaves it empty.
func OnFile(file, _ string, p Problem) checkkit.Finding {
	return checkkit.Finding{File: file, Rule: p.Rule, Message: p.Message, Fix: p.Fix}
}

// Place opens an error line with where it points. It is `file:line: `, which
// the runner reads a line from, or `file: ` when line is 0.
func Place(file string, line int) string {
	if line == 0 {
		return file + ": "
	}
	return file + ":" + strconv.Itoa(line) + ": "
}
