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

// entry is one check's timing in a report. CPU is nil when the runner
// that wrote the report records no CPU time.
type entry struct {
	Name       string   `json:"name"`
	CPU        *float64 `json:"cpuMs"`
	NotStarted bool     `json:"notStarted"`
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

// medians maps each check to the median of its CPU times across reports.
func medians(reports []report) map[string]float64 {
	samples := map[string][]float64{}
	for _, r := range reports {
		r.addSamples(samples)
	}
	out := make(map[string]float64, len(samples))
	for name, s := range samples {
		out[name] = median(s)
	}
	return out
}

// addSamples adds each check's CPU time in r to samples. A check that did
// not start, or one with no CPU time, adds no sample.
func (r report) addSamples(samples map[string][]float64) {
	for _, e := range r.Checks {
		if !e.NotStarted && e.CPU != nil {
			samples[e.Name] = append(samples[e.Name], *e.CPU)
		}
	}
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
