package main

import (
	"fmt"
	"slices"
	"strings"
)

// heading titles the median table wherever it is shown.
const heading = "## Fitness speed against main"

// summary names the collapsed block that holds the method and the table.
const summary = "<summary>Per-check medians and limits</summary>"

// table renders the median table in Markdown: how the check measured,
// then one line per check.
func table(rows []row, s sides, m margins, mt metric) []string {
	lines := []string{
		method(len(s.main), len(s.pr), m, mt), "",
		"| Check | Main ms | PR ms | Limit ms | Result | Main calls | PR calls | PR call ms |",
		"| --- | --- | --- | --- | --- | --- | --- | --- |",
	}
	for _, r := range rows {
		lines = append(lines, r.cells())
	}
	return lines
}

// commentText renders what GitHub shows: the heading and the overview, then
// the method and the table folded in one details block.
func commentText(head string, details []string) string {
	lines := append([]string{heading, "", head, "", "<details>", summary, ""}, details...)
	return strings.Join(append(lines, "", "</details>"), "\n")
}

// overview gives the verdict, the total time on each side and how many
// checks got slower or faster, in one paragraph.
func overview(rows []row, mt metric) string {
	var failed []string
	var mainSum, prSum float64
	slower, faster := 0, 0
	for _, r := range rows {
		if _, fails := r.finding(mt); fails {
			failed = append(failed, r.name)
		}
		if !r.hasMain {
			continue
		}
		mainSum, prSum = mainSum+r.main, prSum+r.pr
		slower, faster = slower+boolInt(r.pr > r.main), faster+boolInt(r.pr < r.main)
	}
	verdict := fmt.Sprintf("Passed: every check stays within its limit, %d in all.", len(rows))
	if len(failed) > 0 {
		verdict = fmt.Sprintf("Failed on %d of %d checks: %s.", len(failed), len(rows), strings.Join(failed, ", "))
	}
	return fmt.Sprintf("%s Total %s is %s ms on this PR against %s ms on main%s; %d checks got slower and %d faster.",
		verdict, mt.name, ms(prSum), ms(mainSum), change(mainSum, prSum), slower, faster)
}

// change is the PR's total against main's as a signed percent, or nothing
// when main took no time.
func change(mainSum, prSum float64) string {
	if mainSum == 0 {
		return ""
	}
	return fmt.Sprintf(" (%+.1f%%)", (prSum-mainSum)/mainSum*100)
}

// boolInt counts a true as one.
func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// method says which time the medians compare, how they were measured and
// when a check fails.
func method(mainRuns, prRuns int, m margins, mt metric) string {
	runs := fmt.Sprintf("%d full runs each", prRuns)
	if mainRuns != prRuns {
		runs = fmt.Sprintf("%d full runs of main and %d of the PR", mainRuns, prRuns)
	}
	return fmt.Sprintf("Median %s per check%s over %s, main and the PR by turns%s. "+
		"A check fails past main plus %d%% or %d ms, whichever is larger.%s", mt.name, mt.means, runs, mt.since, m.pct, m.ms, mt.note)
}

// cells renders the row, with "-" for main where its reports miss the
// check and for calls a runner does not time. A new check shows the cap as
// its limit.
func (r row) cells() string {
	mainCalls, calls, callMs := orDash(r.mainCalls, r.hasMainCalls), orDash(r.calls, r.hasCalls), orDash(r.callMs, r.hasCalls)
	mainMs, limit, result := "-", "-", "missing"
	if r.isNew {
		limit, result = ms(r.limit), "new"
	}
	if r.hasMain {
		mainMs, limit, result = ms(r.main), ms(r.limit), "within"
	}
	if r.overLimit {
		result = "over"
	}
	return fmt.Sprintf("| %s | %s | %s | %s | %s | %s | %s | %s |", r.name, mainMs, ms(r.pr), limit, result, mainCalls, calls, callMs)
}

// orDash renders v when the reports hold it, else "-".
func orDash(v float64, held bool) string {
	if held {
		return ms(v)
	}
	return "-"
}

// nonEmpty drops the blank lines, so each table line shows as one note.
func nonEmpty(lines []string) []string {
	return slices.DeleteFunc(lines, func(l string) bool { return l == "" })
}
