package requirements

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

// usage is one check's run: its own CPU time and its tool calls.
// Each call takes callCPU ms of CPU.
type usage struct{ own, calls, callCPU int }

// callWait is the wall time each tool call takes past its CPU time.
const callWait = 20

// ownReports writes runs reports per side, each check's cpuMs its own CPU
// plus its calls'. Without ownOnMain, main's reports lack ownCpuMs and the
// calls, as an older runner's do.
func ownReports(mainRuns, prRuns map[string]usage, runs int, ownOnMain bool) map[string]string {
	files := map[string]string{}
	for side, checks := range map[string]map[string]usage{"main": mainRuns, "pr": prRuns} {
		for i := range runs {
			files[fmt.Sprintf("perf/%s-%d.json", side, i+1)] = ownReport(checks, ownOnMain || side == "pr")
		}
	}
	return files
}

// ownReport is one run of checks as `fitness --all --json` writes it, with
// ownCpuMs and the calls when own is set.
func ownReport(checks map[string]usage, own bool) string {
	var out []map[string]any
	for name, u := range checks {
		cpu := u.own + u.calls*u.callCPU
		c := map[string]any{"name": name, "ok": true, "ms": cpu + u.calls*callWait, "stage": "fast", "cpuMs": cpu}
		if own {
			var calls []map[string]any
			for range u.calls {
				calls = append(calls, map[string]any{"command": "git status", "ms": u.callCPU + callWait, "cpuMs": u.callCPU})
			}
			c["ownCpuMs"], c["calls"] = u.own, calls
			c["callMs"], c["callCpuMs"] = u.calls*(u.callCPU+callWait), u.calls*u.callCPU
		}
		out = append(out, c)
	}
	raw, _ := json.Marshal(map[string]any{"start": "2026-12-07T00:00:00Z", "elapsedMs": 9, "checks": out})
	return string(raw)
}

// On the PR, cspell makes three tool calls of 100 ms CPU each; its own CPU time stays as on main.
var (
	mainUse = map[string]usage{"cspell": {100, 0, 0}, "gofmt": {10, 0, 0}}
	prUse   = map[string]usage{"cspell": {100, 3, 100}, "gofmt": {10, 0, 0}}
)

func Test0002_1(t *testing.T) {
	t.Parallel()
	out, code := perf(t, ownReports(mainUse, prUse, 3, true), nil, "--reports=perf")
	acceptance.Sees(t, out, code, 0,
		"Median own CPU time per check, its CPU time less its tool calls', over 3 full runs each, main and the PR by turns.",
		"Passed: every check stays within its limit, 2 in all. Total own CPU time is 110 ms on this PR against 110 ms on main",
		columns+" Main calls | PR calls | PR call ms |", "| cspell | 100 | 100 | 150 | within | 0 | 3 | 360 |", "| gofmt | 10 | 10 | 60 | within | 0 | 0 | 0 |")
}

func Test0002_2(t *testing.T) {
	t.Parallel()
	out, code := perf(t, ownReports(mainUse, prUse, 3, false), nil, "--reports=perf")
	acceptance.Sees(t, out, code, 1,
		"Median CPU time per check over 3 full runs each, main and the PR by turns. A check fails past main plus 10% or 50 ms, "+
			"whichever is larger. A runner reports no own CPU time yet, so CPU time stands in.",
		"| cspell | 100 | 400 | 150 | over | - | 3 | 360 |",
		"cspell: its median CPU time is 400 ms on this PR against 100 ms on main, over its limit of 150 ms.")
}
