package main

import (
	"github.com/may-journal/fitness-checks/internal/describe"
	"github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

// main runs the repo's requirement tests in the tests stage. Its total leaves
// a suite of minutes room to finish, where the fast stage stops at 60 s.
func main() {
	d := describe.RepoCheck("requirement-tests")
	d.Stage = checkkit.StageTests
	program.Main(docSource, checkkit.Check{Describe: d, Run: run})
}

// run fails on each failed requirement test, and passes when the repo sets no
// requirements.testCommand.
func run(root string, _ []string) (checkkit.Result, error) {
	errs, notes, err := runTests(root)
	if err != nil {
		return checkkit.Result{}, err
	}
	res := checkkit.Pass(1)
	if len(errs) > 0 {
		res = checkkit.Fail(1, errs...)
	}
	res.Info = notes
	return res, nil
}
