package main

import (
	"github.com/may-journal/fitness-checks/internal/architecture"
	"github.com/may-journal/fitness-checks/internal/describe"
	"github.com/may-journal/fitness-checks/internal/packages"
	"github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

func main() {
	program.Main(docSource, checkkit.Check{
		Describe: describe.RepoCheck("architecture-actors"),
		Run:      run,
	})
}

// run reads the whole model unless the run is architecture.Unmoved, so a
// removed actor fails without a requirement change. The root's actors judge
// the root's docs, and each package with a system context judges its own.
func run(root string, _ []string) (checkkit.Result, error) {
	docs, errs := 0, []string{}
	for _, dir := range packages.Roots() {
		model, err := architecture.LoadPackage(root, dir)
		if err != nil {
			return checkkit.Pass(0), err
		}
		if len(model.Files) > 0 {
			docs += len(model.Requirements)
			errs = append(errs, model.CheckGivens()...)
		}
	}
	if len(errs) > 0 {
		return checkkit.Fail(docs, errs...), nil
	}
	return checkkit.Pass(docs), nil
}
