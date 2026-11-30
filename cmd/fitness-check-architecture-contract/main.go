package main

import (
	"encoding/json"
	"os"
	"slices"

	"github.com/may-journal/fitness-checks/internal/architecture"
	"github.com/may-journal/fitness-checks/internal/config"
	"github.com/may-journal/fitness-checks/internal/describe"
	"github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

func main() {
	program.Configured(docSource, config.Keys(fileConfig{}, configSource), checkkit.Check{
		Describe: describe.RepoCheck("architecture-contract"),
		Run:      run,
	})
}

// modelFlag prints the model the code states, as JSON on standard error,
// before the check judges the views.
const modelFlag = "--model"

func run(root string, args []string) (checkkit.Result, error) {
	if err := printModel(root, args); err != nil {
		return checkkit.Result{}, err
	}
	model, err := architecture.Load(root)
	if err != nil {
		return checkkit.Result{}, err
	}
	return verdict(root, model), nil
}

// verdict judges the views the model read.
func verdict(root string, model architecture.Model) checkkit.Result {
	if len(model.Files) == 0 {
		return noViews(root)
	}
	if len(model.Errors) > 0 {
		return checkkit.Fail(len(model.Files), model.Errors...)
	}
	return checkkit.Pass(len(model.Files))
}

// noViews passes a repo without product code and fails one with it, since
// its code then has no architecture. A scoped run whose changes cannot move
// the views passes with zero files, as it judges none.
func noViews(root string) checkkit.Result {
	if architecture.Unmoved(root) {
		return checkkit.Pass(0)
	}
	code := architecture.ProductCode(root)
	if len(code) == 0 {
		return checkkit.Pass(0)
	}
	return checkkit.Fail(len(code), "docs/architecture/ has no views, but product code such as "+code[0]+" needs them; add the five views to docs/architecture/ or architecture/: "+
		"actors (01-system-context.md), containers (02-containers.md), components (03-components.md), "+
		"code (04-code.md), and journey (05-user-journey.md)")
}

// printModel writes the model Derive reads from root's code, regrouped by
// the architecture key, to standard error, which the engine shows. It
// prints nothing unless args ask for the model.
func printModel(root string, args []string) error {
	if !slices.Contains(args, modelFlag) {
		return nil
	}
	var c fileConfig
	if err := config.Read(root, &c); err != nil {
		return err
	}
	derived := architecture.Derive(root, architecture.Grouping{ComponentFolders: c.Architecture.ComponentFolders, Groups: c.Architecture.Groups})
	out := json.NewEncoder(os.Stderr)
	out.SetIndent("", "  ")
	return out.Encode(derived)
}
