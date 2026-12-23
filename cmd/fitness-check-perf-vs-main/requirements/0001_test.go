// Package requirements proves the perf-vs-main check's docs/requirements
// as a user meets them. Each test runs the installer at FITNESS_INSTALL in a
// copied example repo holding the reports CI saves.
package requirements

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

// TestMain lets this test binary stand in for gh, which posts the comment.
func TestMain(m *testing.M) { acceptance.Main(m, "gh") }

// Why the rule exists and the next step, as each failure says them.
const (
	why  = "No PR may make fitness slower than main, so the suite stays fast enough to run on every change."
	next = "Next: run `fitness --all --json=run.json` then `fitness perf run.json` on main and on this branch, find the work this PR added to cspell, and remove it. Never raise perfMarginPct or perfMarginMs, and keep no result between runs to pass."
)

// The table's heading, its columns, the block that folds it, and the
// marker that ends the comment.
const (
	heading   = "## Fitness speed against main"
	columns   = "| Check | Main ms | PR ms | Limit ms | Result |"
	foldTitle = "<summary>Per-check medians and limits</summary>"
	folded    = "<details>\n" + foldTitle + "\n\nMedian CPU time"
	marker    = "<!-- fitness:perf-vs-main -->"
)

// runs maps each check to one time per run, where -1 marks a run it did not start.
// The absent value marks a report with no row for it.
type runs map[string][]int

// absent marks a run whose report lists no row for the check.
const absent = -2

// reports writes each side's runs under perf/ as CI saves them. Without
// mainCPU, main's reports lack cpuMs as an older runner's do.
func reports(mainRuns, prRuns runs, mainCPU bool) map[string]string {
	files := map[string]string{}
	for side, r := range map[string]runs{"main": mainRuns, "pr": prRuns} {
		for i := range runCount(r) {
			files[fmt.Sprintf("perf/%s-%d.json", side, i+1)] = report(r, i, mainCPU || side == "pr")
		}
	}
	return files
}

// runCount is how many runs r holds.
func runCount(r runs) int {
	for _, times := range r {
		return len(times)
	}
	return 0
}

// report is run i of r as `fitness --all --json` writes it. With cpu the
// time is cpuMs and the wall time one more, so a test sees which one counts.
func report(r runs, i int, cpu bool) string {
	var checks []map[string]any
	for name, times := range r {
		if times[i] == absent {
			continue
		}
		c := map[string]any{"name": name, "ok": true, "ms": times[i], "stage": "fast", "notStarted": times[i] < 0}
		if cpu && times[i] >= 0 {
			c["cpuMs"], c["ms"] = times[i], times[i]+1
		}
		checks = append(checks, c)
	}
	raw, _ := json.Marshal(map[string]any{"start": "2026-12-07T00:00:00Z", "elapsedMs": 9, "checks": checks})
	return string(raw)
}

// perf runs the check on happyRepo with files written over it and env added.
func perf(t *testing.T, files map[string]string, env []string, args ...string) (string, int) {
	t.Helper()
	repo := acceptance.Example(t, "happyRepo", files)
	return acceptance.Fitness(t, repo, env, append([]string{"perf-vs-main"}, args...)...)
}

func Test0001_1(t *testing.T) {
	t.Parallel()
	out, code := acceptance.Fitness(t, acceptance.Example(t, "happyRepo", nil), nil, "explain", "perf-vs-main")
	acceptance.Sees(t, out, code, 0, "perfMarginPct", "10", "perfMarginMs", "50", "perfNewCheckMs", "500")
}

func Test0001_2(t *testing.T) {
	t.Parallel()
	out, code := perf(t, nil, nil)
	acceptance.Sees(t, out, code, 0, "All 1 checks passed")
	if strings.Contains(out, heading) {
		t.Errorf("a run without --reports judges nothing, yet it showed the table:\n%s", out)
	}
}

func Test0001_3(t *testing.T) {
	t.Parallel()
	t.Run("0001.3.1 a check over its limit fails with why and the next step", func(t *testing.T) {
		t.Parallel()
		files := reports(runs{"cspell": {100, 90, 110, 100}}, runs{"cspell": {200, 180, 170, 190}}, true)
		out, code := perf(t, files, nil, "--reports=perf")
		acceptance.Sees(t, out, code, 1,
			"cspell: its median CPU time is 185 ms on this PR against 100 ms on main, over its limit of 150 ms.", why, next,
			"Failed on 1 of 1 checks: cspell. Total CPU time is 185 ms on this PR against 100 ms on main (+85.0%)")
	})
	t.Run("0001.3.2 checks within their limit pass and show the table", func(t *testing.T) {
		t.Parallel()
		files := reports(
			runs{"cspell": {1000, 1000, 1000}, "gofmt": {10, 10, 10}},
			runs{"cspell": {1090, 1100, 1080}, "gofmt": {50, 60, -1}}, true)
		out, code := perf(t, files, nil, "--reports", "perf")
		acceptance.Sees(t, out, code, 0, heading,
			"Passed: every check stays within its limit, 2 in all. Total CPU time is 1145 ms on this PR against 1010 ms on main (+13.4%); "+
				"2 checks got slower and 0 faster.",
			"Median CPU time per check over 3 full runs each, main and the PR by turns. A check fails past main plus 10% or 50 ms, whichever is larger.",
			columns, "| cspell | 1000 | 1090 | 1100 | within |", "| gofmt | 10 | 55 | 60 | within |")
		if seen := acceptance.Read(out); strings.Index(seen, "| cspell |") > strings.Index(seen, "| gofmt |") {
			t.Errorf("the table must list the largest growth first:\n%s", out)
		}
	})
	t.Run("0001.3.3 perfMarginPct and perfMarginMs set the limit", func(t *testing.T) {
		t.Parallel()
		files := reports(runs{"cspell": {1000}, "gofmt": {10}}, runs{"cspell": {1150}, "gofmt": {25}}, true)
		files[".fitnessrc.json"] = `{"perfMarginPct": 20, "perfMarginMs": 10}`
		out, code := perf(t, files, nil, "--reports=perf")
		acceptance.Sees(t, out, code, 1, "| cspell | 1000 | 1150 | 1200 | within |", "| gofmt | 10 | 25 | 20 | over |",
			"gofmt: its median CPU time is 25 ms on this PR against 10 ms on main, over its limit of 20 ms.")
		files[".fitnessrc.json"] = `{"perfMarginPct": 0, "perfMarginMs": -5}`
		out, code = perf(t, files, nil, "--reports=perf")
		acceptance.Sees(t, out, code, 1, "| cspell | 1000 | 1150 | 1100 | over |", "| gofmt | 10 | 25 | 60 | within |")
	})
	t.Run("0001.3.4 a main runner with no CPU time compares wall time", func(t *testing.T) {
		t.Parallel()
		files := reports(runs{"cspell": {100, 120, 110}, "gofmt": {1000, 1000, 1000}},
			runs{"cspell": {900, 900, 900}, "gofmt": {1000, 1000, 1000}}, false)
		out, code := perf(t, files, nil, "--reports=perf")
		acceptance.Sees(t, out, code, 1,
			"Median wall time per check over 3 full runs each, main and the PR by turns, since a runner reports no processor time yet.",
			"| cspell | 110 | 901 | 160 | over |", "| gofmt | 1000 | 1001 | 1100 | within |",
			"cspell: its median wall time is 901 ms on this PR against 110 ms on main, over its limit of 160 ms.")
	})
	t.Run("0001.3.5 a check main's reports miss fails with why and the next step", func(t *testing.T) {
		t.Parallel()
		files := reports(runs{"gofmt": {10, 10}, "changelog": {5, absent}}, runs{"gofmt": {10, 10}, "changelog": {5, 5}}, true)
		out, code := perf(t, files, nil, "--reports=perf")
		acceptance.Sees(t, out, code, 1, "| changelog | - | 5 | - | missing |",
			"changelog: main's reports hold no CPU time for this check, so its 5 ms on this PR has nothing to compare with.",
			"No PR may make fitness slower than main, so each check needs main's number to compare.",
			"Next: make main's runner report changelog, or rerun the speed job if main's build failed.")
		out, code = perf(t, reports(runs{"gofmt": {-1}}, runs{"gofmt": {10}}, true), nil, "--reports=perf")
		acceptance.Sees(t, out, code, 1, "| gofmt | - | 10 | - | missing |", "Next: make main's runner report gofmt")
	})
	t.Run("0001.3.6 a new check passes under the cap and fails over it", func(t *testing.T) {
		t.Parallel()
		out, code := perf(t, reports(runs{"gofmt": {10}}, runs{"gofmt": {10}, "changelog": {400}}, true), nil, "--reports=perf")
		acceptance.Sees(t, out, code, 0, "| changelog | - | 400 | 500 | new |", "| gofmt | 10 | 10 | 60 | within |")
		out, code = perf(t, reports(runs{"gofmt": {10}}, runs{"gofmt": {10}, "changelog": {600}}, true), nil, "--reports=perf")
		acceptance.Sees(t, out, code, 1, "| changelog | - | 600 | 500 | over |",
			"changelog: this new check's median CPU time is 600 ms on this PR, over the 500 ms cap on new checks.",
			"A new check has no main number to compare, so an absolute cap keeps it from slowing the suite.",
			"Next: make changelog faster until its median fits the cap. Never raise perfNewCheckMs to pass.")
	})
}

func Test0001_4(t *testing.T) {
	t.Parallel()
	steps := "Next: pass --reports the folder where CI saved main-1.json to main-N.json and pr-1.json to pr-N.json"
	out, code := perf(t, nil, nil, "--reports=gone")
	acceptance.Sees(t, out, code, 1, "which is no readable folder", steps)
	out, code = perf(t, reports(runs{"cspell": {1}}, nil, true), nil, "--reports=perf")
	acceptance.Sees(t, out, code, 1, "holds no pr-*.json report", steps)
	out, code = perf(t, reports(nil, runs{"cspell": {1}}, true), nil, "--reports=perf")
	acceptance.Sees(t, out, code, 1, "holds no main-*.json report", steps)
}

func Test0001_5(t *testing.T) {
	t.Parallel()
	// The first run finds no comment and posts one; the next edits comment 77.
	for _, existing := range []string{"", "77\n"} {
		rp := acceptance.StandIn(t, map[string][]acceptance.Response{"gh": {
			{Match: []string{"--paginate", "repos/acme/app/issues/12/comments", marker}, Stdout: existing},
			{Match: []string{"-X PATCH repos/acme/app/issues/comments/77"}},
			{Match: []string{"-X POST repos/acme/app/issues/12/comments"}},
		}})
		dir := t.TempDir()
		event, summary := filepath.Join(dir, "event.json"), filepath.Join(dir, "summary.md")
		acceptance.MustDo(t, os.WriteFile(event, []byte(`{"number":12,"pull_request":{"number":12}}`), 0o644))
		env := append(rp.Env, "GITHUB_ACTIONS=true", "GITHUB_BASE_REF=main", "GITHUB_EVENT_NAME=pull_request", "GITHUB_EVENT_PATH="+event,
			"GITHUB_REPOSITORY=acme/app", "GITHUB_STEP_SUMMARY="+summary)
		out, code := perf(t, reports(runs{"cspell": {100}}, runs{"cspell": {100}}, true), env, "--reports=perf")
		acceptance.Sees(t, out, code, 0, columns)
		written, err := os.ReadFile(summary)
		acceptance.MustDo(t, err)
		acceptance.Sees(t, string(written), 0, 0, heading, "| cspell | 100 | 100 | 150 | within |", folded, "</details>")
		opensWithOverview(t, string(written))
		verb := map[string]string{"": "-X POST repos/acme/app/issues/12/comments", "77\n": "-X PATCH repos/acme/app/issues/comments/77"}[existing]
		if !rp.Called("gh", verb, "Passed: every check stays within its limit", foldTitle, "| cspell | 100 | 100 | 150 | within |", "</details>", marker) {
			t.Errorf("gh must %s the table ending in the marker, got calls:\n%s", verb, strings.Join(rp.Calls("gh"), "\n"))
		}
	}
	out, code := perf(t, reports(runs{"cspell": {100}}, runs{"cspell": {200}}, true), []string{"GITHUB_ACTIONS=true"}, "--reports=perf")
	acceptance.Sees(t, out, code, 1, "::error::perf-vs-main: cspell: its median CPU time is 200 ms")
	if strings.Contains(out, "::error file=") {
		t.Errorf("a run time sits in no file, yet its annotation names one:\n%s", out)
	}
}

// opensWithOverview asserts the overview comes before the details block
// and the table sits inside it.
func opensWithOverview(t *testing.T, shown string) {
	t.Helper()
	over, fold := strings.Index(shown, "Passed: every check stays within its limit, 1 in all."), strings.Index(shown, "<details>")
	if over < 0 || over > fold || strings.Index(shown, columns) < fold {
		t.Errorf("the comment must open with the overview and fold the table in its details block:\n%s", shown)
	}
}
