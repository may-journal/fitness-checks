package main

import (
	"fmt"
	"slices"
	"strings"
)

// heading titles the median table wherever it is shown.
const heading = "## Fitness speed against main"

// table renders the median table in Markdown: a heading, how the check
// measured, then one line per check.
func table(rows []row, s sides, m margins) string {
	lines := []string{
		heading, "", method(len(s.main), len(s.pr), m), "",
		"| Check | Main ms | PR ms | Limit ms | Result |",
		"| --- | --- | --- | --- | --- |",
	}
	for _, r := range rows {
		lines = append(lines, r.cells())
	}
	return strings.Join(lines, "\n")
}

// method says how the medians were measured and when a check fails.
func method(mainRuns, prRuns int, m margins) string {
	runs := fmt.Sprintf("%d full runs each", prRuns)
	if mainRuns != prRuns {
		runs = fmt.Sprintf("%d full runs of main and %d of the PR", mainRuns, prRuns)
	}
	return fmt.Sprintf("Median CPU time per check over %s, main and the PR by turns. "+
		"A check fails past main plus %d%% or %d ms, whichever is larger.", runs, m.pct, m.ms)
}

// cells renders the row, with "-" where main did not run the check.
func (r row) cells() string {
	mainMs, limit, result := "-", "-", "within"
	if r.hasMain {
		mainMs, limit = ms(r.main), ms(r.limit)
	}
	if r.overLimit {
		result = "over"
	}
	return fmt.Sprintf("| %s | %s | %s | %s | %s |", r.name, mainMs, ms(r.pr), limit, result)
}

// nonEmpty drops the blank lines, so each table line shows as one note.
func nonEmpty(lines []string) []string {
	return slices.DeleteFunc(lines, func(l string) bool { return l == "" })
}
