package main

import (
	"fmt"
	"regexp"

	"github.com/may-journal/fitness-checks/internal/diagrams"
	"github.com/may-journal/fitness-checks/internal/findings"
	"github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-runner/go/pkg/mdx"
	"github.com/may-journal/fitness-runner/go/pkg/mermaid"
)

func main() {
	program.Main(docSource, diagrams.Check("mermaid-callout-why", mdx.WithMDX, mermaid.RunDocCheck, validateDoc))
}

// whyCell matches a header cell naming the Why column — the TS WHY regex.
var whyCell = regexp.MustCompile(`(?i)^why$`)

// cellAt returns row[i], or the empty string past the end — the TS
// nullish-coalescing fallback on a missing cell.
func cellAt(row []string, i int) string {
	if i >= 0 && i < len(row) {
		return row[i]
	}
	return ""
}

// isNumberedRowMissingWhy reports whether a row has a callout label, such as "1", "[1]" or "A", but a blank Why cell.
func isNumberedRowMissingWhy(row []string, whyIndex int) bool {
	return mermaid.RowLabel(row) != "" && cellAt(row, whyIndex) == ""
}

// rowsBelowHeader is how far under its header a table's first row sits, past
// the separator. The rows follow one per line.
const rowsBelowHeader = 2

// whyErrorsForTable returns the errors for one table: a missing Why column,
// or numbered rows with an empty Why cell.
func whyErrorsForTable(file string, table *mermaid.CalloutTableBlock) []string {
	whyIndex := whyColumnIndex(table.Header)
	if whyIndex == -1 {
		return []string{findings.Place(file, table.Line) + `callout table is missing a "Why" column`}
	}
	var errors []string
	for i, row := range table.Rows {
		if isNumberedRowMissingWhy(row, whyIndex) {
			errors = append(errors, findings.Place(file, table.Line+rowsBelowHeader+i)+
				fmt.Sprintf(`callout table row %s has an empty "Why" cell`, row[0]))
		}
	}
	return errors
}

// whyColumnIndex returns the index of the first header cell naming the Why
// column, or -1 when the table has none.
func whyColumnIndex(header []string) int {
	for i, cell := range header {
		if whyCell.MatchString(cell) {
			return i
		}
	}
	return -1
}

// validateDoc collects the Why-column errors for every callout table in one
// markdown document.
func validateDoc(file, content string) []string {
	var errors []string
	for _, block := range mermaid.ParseDoc(content) {
		if table, ok := block.(*mermaid.CalloutTableBlock); ok {
			errors = append(errors, whyErrorsForTable(file, table)...)
		}
	}
	return errors
}
