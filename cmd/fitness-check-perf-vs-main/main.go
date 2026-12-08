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

// metric is the time both sides compare: CPU time when every report records
// it, else wall time.
type metric struct {
	cpu  bool
	name string
}

// metricOf picks CPU time when every started check on both sides records
// it, and wall time otherwise, so the sides never mix measures.
func metricOf(s sides) metric {
	if everyCPU(s) {
		return metric{cpu: true, name: "CPU time"}
	}
	return metric{name: "wall time"}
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

// margins are how far a check may grow past main. It may grow by a percent
// of main's median or a number of milliseconds, whichever is larger.
type margins struct{ pct, ms int }

// readMargins reads perfMarginPct and perfMarginMs; a missing, zero or
// negative value takes its default.
func readMargins(root string) (margins, error) {
	var c fileConfig
	err := config.Read(root, &c)
	return margins{orDefault(c.PerfMarginPct, defaults.PerfMarginPct), orDefault(c.PerfMarginMs, defaults.PerfMarginMs)}, err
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

// row is one check's medians and verdict.
type row struct {
	name               string
	main, pr, limit    float64
	hasMain, overLimit bool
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
	rows := compare(medians(s.main, mt.cpu), medians(s.pr, mt.cpu), m)
	text := table(rows, s, m, mt)
	info := append(nonEmpty(strings.Split(text, "\n")), publish(text)...)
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

// finding fails a check main's reports miss or one over its limit; a check
// within its limit gives false.
func (r row) finding(mt metric) (checkkit.Finding, bool) {
	if !r.hasMain {
		return checkkit.Finding{
			Rule: missingRule,
			Message: fmt.Sprintf("%s: main's reports hold no %s for this check, so its %s ms on this PR has nothing to compare with. %s",
				r.name, mt.name, ms(r.pr), whyMain),
			Fix: fmt.Sprintf(nextMain, r.name),
		}, true
	}
	return checkkit.Finding{
		Rule: rule,
		Message: fmt.Sprintf("%s: its median %s is %s ms on this PR against %s ms on main, over its limit of %s ms. %s",
			r.name, mt.name, ms(r.pr), ms(r.main), ms(r.limit), why),
		Fix: fmt.Sprintf(nextFix, r.name),
	}, r.overLimit
}

// line renders a finding as what is wrong, why, and the next step.
func line(f checkkit.Finding) string {
	return f.Message + " Next: " + f.Fix + "."
}

// compare builds a row for each check the PR ran, largest growth first.
func compare(mainMs, prMs map[string]float64, m margins) []row {
	rows := make([]row, 0, len(prMs))
	for name, pr := range prMs {
		r := row{name: name, pr: pr}
		r.main, r.hasMain = mainMs[name]
		if r.hasMain {
			r.limit = m.limit(r.main)
			r.overLimit = pr > r.limit
		}
		rows = append(rows, r)
	}
	slices.SortFunc(rows, func(a, b row) int {
		return cmp.Or(cmp.Compare(b.growth(), a.growth()), strings.Compare(a.name, b.name))
	})
	return rows
}

// ms renders milliseconds to one decimal place at most.
func ms(v float64) string {
	return strconv.FormatFloat(math.Round(v*10)/10, 'f', -1, 64)
}
