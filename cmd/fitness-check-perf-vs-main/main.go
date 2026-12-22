package main

import (
	"cmp"
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/may-journal/fitness-checks/internal/config"
	"github.com/may-journal/fitness-checks/internal/findings"
	"github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

func main() {
	program.Configured(docSource, config.Keys(defaults, configSource), checkkit.Check{
		Describe: checkkit.Describe{
			Name:  "perf-vs-main",
			Scope: checkkit.ScopeFiles,
		},
		Run: run,
	})
}

// reportsFlag is the passthrough flag that names the folder of saved reports.
const reportsFlag = "--reports"

// The rule each failure names, why it holds, and the next step.
const (
	rule    = "slower-than-main"
	why     = "No PR may make fitness slower than main, so the suite stays fast enough to run on every change."
	nextFix = "run `fitness --all --json=run.json` then `fitness perf run.json` on main and on this branch, " +
		"find the work this PR added to %s, and remove it. Never raise perfMarginPct or perfMarginMs, " +
		"and keep no result between runs to pass"
)

// The rule a check main's reports miss breaks, why it holds, and the next step.
const (
	missingRule = "missing-from-main"
	whyMain     = "No PR may make fitness slower than main, so each check needs main's number to compare."
	nextMain    = "make main's runner report %s, or rerun the speed job if main's build failed"
)

// The rule a new check over the cap breaks, why it holds, and the next step.
const (
	newRule = "new-check-over-cap"
	whyNew  = "A new check has no main number to compare, so an absolute cap keeps it from slowing the suite."
	nextNew = "make %s faster until its median fits the cap. Never raise perfNewCheckMs to pass"
)

// metric is the time both sides compare, read by pick and shown by name.
// The method line adds means, since and note to say why it was chosen.
type metric struct {
	pick                     func(entry) *float64
	name, means, since, note string
}

// The measures from finest to coarsest: own CPU time leaves tool calls out,
// so a check is judged on its own work.
var (
	ownCPU  = metric{pick: func(e entry) *float64 { return e.Own }, name: "own CPU time", means: ", its CPU time less its tool calls',"}
	cpuTime = metric{pick: func(e entry) *float64 { return e.CPU }, name: "CPU time",
		note: " A runner reports no own CPU time yet, so CPU time stands in."}
	wallTime = metric{pick: func(e entry) *float64 { return e.Wall }, name: "wall time",
		since: ", since a runner reports no processor time yet"}
)

// metricOf picks the finest measure every started check on both sides
// records, so the sides never mix measures.
func metricOf(s sides) metric {
	for _, mt := range []metric{ownCPU, cpuTime} {
		if everyHas(s, mt.pick) {
			return mt
		}
	}
	return wallTime
}

// run judges nothing without --reports, so an ordinary suite run stays
// quiet. With it, each check's median time on the PR must stay within
// its limit over main's.
func run(root string, args []string) (checkkit.Result, error) {
	dir, given := reportsDir(args)
	if !given {
		return checkkit.Pass(-1), nil
	}
	m, err := readMargins(root)
	if err != nil {
		return checkkit.Fail(-1, err.Error()), nil
	}
	s, err := readSides(inRoot(root, dir))
	if err != nil {
		return checkkit.Fail(-1, err.Error()), nil
	}
	return judge(s, m), nil
}

// reportsDir is the folder --reports names, in either --reports=<dir> or
// --reports <dir> form, and whether the flag was given at all.
func reportsDir(args []string) (string, bool) {
	for i, a := range args {
		if dir, ok := strings.CutPrefix(a, reportsFlag+"="); ok {
			return dir, true
		}
		if a == reportsFlag {
			return strings.Join(args[i+1:min(i+2, len(args))], ""), true
		}
	}
	return "", false
}

// inRoot resolves a relative dir against the repo root.
func inRoot(root, dir string) string {
	if dir == "" || filepath.IsAbs(dir) {
		return dir
	}
	return filepath.Join(root, dir)
}

// margins let a check grow past main by the larger of pct and ms, and cap a new check at newMs.
type margins struct{ pct, ms, newMs int }

// readMargins reads perfMarginPct, perfMarginMs and perfNewCheckMs; a
// missing, zero or negative value takes its default.
func readMargins(root string) (margins, error) {
	var c fileConfig
	err := config.Read(root, &c)
	return margins{
		orDefault(c.PerfMarginPct, defaults.PerfMarginPct),
		orDefault(c.PerfMarginMs, defaults.PerfMarginMs),
		orDefault(c.PerfNewCheckMs, defaults.PerfNewCheckMs),
	}, err
}

// orDefault is v when it is positive, else def.
func orDefault(v, def int) int {
	if v > 0 {
		return v
	}
	return def
}

// limit is the most time a check may take on the PR given main's median.
func (m margins) limit(main float64) float64 {
	return main + math.Max(main*float64(m.pct)/100, float64(m.ms))
}

// row is one check's medians and verdict. A new check is one no main report
// lists; its limit is the cap on new checks.
type row struct {
	name                      string
	main, pr, limit           float64
	hasMain, isNew, overLimit bool
	// calls and callMs are the PR's median tool calls and their wall time,
	// and mainCalls main's. A has flag is false when a runner times no calls.
	calls, callMs, mainCalls float64
	hasCalls, hasMainCalls   bool
}

// withCalls sets each row's median tool calls on both sides and their time on the PR.
func withCalls(rows []row, s sides) {
	counts, times := medians(s.pr, entry.callCount), medians(s.pr, func(e entry) *float64 { return e.CallMs })
	mainCounts := medians(s.main, entry.callCount)
	for i := range rows {
		name := rows[i].name
		rows[i].calls, rows[i].hasCalls = counts[name]
		rows[i].mainCalls, rows[i].hasMainCalls = mainCounts[name]
		rows[i].callMs = times[name]
	}
}

// growth is how much time the PR added to the check; a check main did
// not run grew by all of it.
func (r row) growth() float64 {
	return r.pr - r.main
}

// judge compares each check the PR ran with main's median, then shows the
// table and publishes it.
func judge(s sides, m margins) checkkit.Result {
	mt := metricOf(s)
	base := baseline{medians(s.main, mt.pick), listed(s.main), len(s.main)}
	rows := compare(base, medians(s.pr, mt.pick), m)
	withCalls(rows, s)
	head, details := overview(rows, mt), table(rows, s, m, mt)
	info := append(nonEmpty(append([]string{heading, head}, details...)), publish(commentText(head, details))...)
	var found []checkkit.Finding
	for _, r := range rows {
		if f, failed := r.finding(mt); failed {
			found = append(found, f)
		}
	}
	res := checkkit.Found(len(rows), line, found...)
	res.Info = info
	return res
}

// noFile says why no finding names a place: a slow check has no one line.
const noFile = "a run time sits in no file"

// finding fails a check main's reports miss or one over its limit; a check
// within its limit gives false.
func (r row) finding(mt metric) (checkkit.Finding, bool) {
	if r.isNew {
		return findings.OnFile("", noFile, findings.Problem{
			Rule: newRule,
			Message: fmt.Sprintf("%s: this new check's median %s is %s ms on this PR, over the %s ms cap on new checks. %s",
				r.name, mt.name, ms(r.pr), ms(r.limit), whyNew),
			Fix: fmt.Sprintf(nextNew, r.name),
		}), r.overLimit
	}
	if !r.hasMain {
		return findings.OnFile("", noFile, findings.Problem{
			Rule: missingRule,
			Message: fmt.Sprintf("%s: main's reports hold no %s for this check, so its %s ms on this PR has nothing to compare with. %s",
				r.name, mt.name, ms(r.pr), whyMain),
			Fix: fmt.Sprintf(nextMain, r.name),
		}), true
	}
	return findings.OnFile("", noFile, findings.Problem{
		Rule: rule,
		Message: fmt.Sprintf("%s: its median %s is %s ms on this PR against %s ms on main, over its limit of %s ms. %s",
			r.name, mt.name, ms(r.pr), ms(r.main), ms(r.limit), why),
		Fix: fmt.Sprintf(nextFix, r.name),
	}), r.overLimit
}

// line renders a finding as what is wrong, why, and the next step.
func line(f checkkit.Finding) string {
	return f.Message + " Next: " + f.Fix + "."
}

// baseline is what main's reports give each check: its median, how many
// reports list it, and how many reports there are.
type baseline struct {
	medians map[string]float64
	listed  map[string]int
	reports int
}

// compare builds a row for each check the PR ran, largest growth first.
func compare(base baseline, prMs map[string]float64, m margins) []row {
	rows := make([]row, 0, len(prMs))
	for name, pr := range prMs {
		rows = append(rows, base.row(name, pr, m))
	}
	slices.SortFunc(rows, func(a, b row) int {
		return cmp.Or(cmp.Compare(b.growth(), a.growth()), strings.Compare(a.name, b.name))
	})
	return rows
}

// row judges one check the PR ran against the cap on new checks or its limit over main.
func (base baseline) row(name string, pr float64, m margins) row {
	r := row{name: name, pr: pr}
	if base.listed[name] == 0 {
		r.isNew, r.limit = true, float64(m.newMs)
		r.overLimit = pr > r.limit
		return r
	}
	r.main, r.hasMain = base.mainOf(name)
	if r.hasMain {
		r.limit = m.limit(r.main)
		r.overLimit = pr > r.limit
	}
	return r
}

// mainOf gives main's median for a check only when every main report lists it.
func (base baseline) mainOf(name string) (float64, bool) {
	v, ok := base.medians[name]
	return v, ok && base.listed[name] == base.reports
}

// ms renders milliseconds to one decimal place at most.
func ms(v float64) string {
	return strconv.FormatFloat(math.Round(v*10)/10, 'f', -1, 64)
}
