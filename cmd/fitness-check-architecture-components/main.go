package main

import (
	"slices"

	"github.com/may-journal/fitness-checks/internal/architecture"
	"github.com/may-journal/fitness-checks/internal/describe"
	"github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

func main() {
	program.Main(docSource, checkkit.Check{
		Describe: describe.RepoCheck("architecture-components"),
		Run:      run,
	})
}

// fixFlag writes the containers and components views from the model the
// code states before the check judges.
const fixFlag = "--fix"

// run reads the whole model unless the run is architecture.Unmoved, so a
// change to one side still meets the other.
func run(root string, args []string) (checkkit.Result, error) {
	if err := fix(root, args); err != nil {
		return checkkit.Result{}, err
	}
	model, err := architecture.Load(root)
	if err != nil || len(model.Files) == 0 {
		return checkkit.Pass(0), err
	}
	c := model.Components()
	if len(c.Errors) > 0 {
		return checkkit.Fail(c.Files, c.Errors...), nil
	}
	return checkkit.Pass(c.Files), nil
}

// fix writes the views when args ask for it.
func fix(root string, args []string) error {
	if !slices.Contains(args, fixFlag) {
		return nil
	}
	return architecture.RewriteViews(root)
}
