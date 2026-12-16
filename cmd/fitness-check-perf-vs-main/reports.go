package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

// report is the part of a `fitness --all --json` report this check reads.
type report struct {
	Checks []entry `json:"checks"`
}

// entry is one check's timing in a report; a time its runner does not record
// is nil. Own is CPU less the tool calls'.
type entry struct {
	Name       string            `json:"name"`
	CPU        *float64          `json:"cpuMs"`
	Own        *float64          `json:"ownCpuMs"`
	Wall       *float64          `json:"ms"`
	Calls      []json.RawMessage `json:"calls"`
	CallMs     *float64          `json:"callMs"`
	NotStarted bool              `json:"notStarted"`
}

// callCount is how many tool calls the entry lists, nil when its runner
// times no tool calls.
func (e entry) callCount() *float64 {
	if e.CallMs == nil {
		return nil
	}
	n := float64(len(e.Calls))
	return &n
}

// sides holds the reports of main's runner and the PR's runner.
type sides struct{ main, pr []report }

// The two sides, as the report file names start.
const (
	mainSide = "main"
	prSide   = "pr"
)

// howToSave is the next step for a reports folder that cannot be judged.
const howToSave = "Next: pass --reports the folder where CI saved main-1.json to main-N.json and pr-1.json to pr-N.json, " +
	"each written by `fitness --all --json=<file>` from main's runner and the PR's runner by turns."

// readSides reads every main-*.json and pr-*.json report in dir.
func readSides(dir string) (sides, error) {
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return sides{}, fmt.Errorf("--reports names %q, which is no readable folder. %s", dir, howToSave)
	}
	mainReports, err := readSide(dir, mainSide)
	if err != nil {
		return sides{}, err
	}
	prReports, err := readSide(dir, prSide)
	return sides{mainReports, prReports}, err
}

// readSide reads each <side>-*.json report in dir, failing when there is
// none or one does not parse.
func readSide(dir, side string) ([]report, error) {
	paths, _ := filepath.Glob(filepath.Join(dir, side+"-*.json"))
	if len(paths) == 0 {
		return nil, fmt.Errorf("%s holds no %s-*.json report. %s", dir, side, howToSave)
	}
	reports := make([]report, len(paths))
	for i, p := range paths {
		raw, err := os.ReadFile(p)
		if err == nil {
			err = json.Unmarshal(raw, &reports[i])
		}
		if err != nil {
			return nil, fmt.Errorf("%s cannot be read as a fitness report: %v. %s", p, err, howToSave)
		}
	}
	return reports, nil
}

// medians maps each check to the median across reports of the value pick
// reads from its entry.
func medians(reports []report, pick func(entry) *float64) map[string]float64 {
	samples := map[string][]float64{}
	for _, r := range reports {
		r.addSamples(samples, pick)
	}
	out := make(map[string]float64, len(samples))
	for name, s := range samples {
		out[name] = median(s)
	}
	return out
}

// addSamples adds the value pick reads from each check in r to samples. A
// check that did not start, or one without that value, adds no sample.
func (r report) addSamples(samples map[string][]float64, pick func(entry) *float64) {
	for _, e := range r.Checks {
		if t := pick(e); !e.NotStarted && t != nil {
			samples[e.Name] = append(samples[e.Name], *t)
		}
	}
}

// everyHas reports whether pick reads a value from every started check on
// both sides, so the two sides compare the same measure.
func everyHas(s sides, pick func(entry) *float64) bool {
	for _, r := range slices.Concat(s.main, s.pr) {
		if slices.ContainsFunc(r.Checks, func(e entry) bool { return !e.NotStarted && pick(e) == nil }) {
			return false
		}
	}
	return true
}

// median is the middle of s, or the mean of the two middle values when s
// has an even count. s is never empty.
func median(s []float64) float64 {
	slices.Sort(s)
	mid := len(s) / 2
	if len(s)%2 == 1 {
		return s[mid]
	}
	return (s[mid-1] + s[mid]) / 2
}

// listed counts, for each check, how many reports hold a row for it,
// started or not.
func listed(reports []report) map[string]int {
	counts := map[string]int{}
	for _, r := range reports {
		for _, name := range r.names() {
			counts[name]++
		}
	}
	return counts
}

// names lists each check r holds a row for, once.
func (r report) names() []string {
	var out []string
	for _, e := range r.Checks {
		if !slices.Contains(out, e.Name) {
			out = append(out, e.Name)
		}
	}
	return out
}
