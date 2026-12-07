package main

import (
	"cmp"
	"encoding/json"

	"github.com/may-journal/fitness-checks/internal/config"
	"github.com/may-journal/fitness-checks/internal/match"
	"github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-runner/go/pkg/bodycheck"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

func main() {
	program.Configured(docSource, config.Keys(defaults, configSource), checkkit.Check{
		Describe: checkkit.Describe{
			Name:       "no-inline-scripts",
			Scope:      checkkit.ScopeBlob,
			Files:      match.Exact(bashCommandPath),
			MinFitness: match.VirtualSince,
		},
		Run: run,
	})
}

// bashCommandPath is the virtual path the runner gives a Bash command an
// agent is about to run at.
const bashCommandPath = ".fitness/targets/bash-command.json"

// bashCommand is the JSON the runner writes at bashCommandPath.
type bashCommand struct {
	Command string `json:"command"`
	Cwd     string `json:"cwd"`
}

// run fails a Bash command that runs inline interpreter code or writes a
// script outside the repo's scripts folder.
func run(root string, args []string) (checkkit.Result, error) {
	return bodycheck.RunIf(args, isCommand, func(body string) []string {
		c, _ := commandOf(body)
		cwd := cmp.Or(c.Cwd, root)
		reason := gateRun{scriptGate: loadGate(root), root: repoRoot(cwd, cwd)}.judge(c.Command, cwd)
		if reason == "" {
			return nil
		}
		return []string{reason}
	})
}

// commandOf reads the Bash command a body holds.
func commandOf(body string) (bashCommand, error) {
	var c bashCommand
	err := json.Unmarshal([]byte(body), &c)
	return c, err
}

// isCommand reports whether body holds a Bash command, so a piped text of
// another kind passes inert.
func isCommand(body string) bool {
	c, err := commandOf(body)
	return err == nil && c.Command != ""
}
