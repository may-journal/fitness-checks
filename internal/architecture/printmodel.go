package architecture

import (
	"encoding/json"
	"os"
	"slices"

	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

// ModelFlag asks a check to print the model its code states.
const ModelFlag = "--model"

// ModelRun is the run of a check for one language, named as its Technology
// such as "Go". It prints the model that language's files state when args
// hold ModelFlag, and fails on each error the reading lists.
func ModelRun(language string) func(root string, args []string) (checkkit.Result, error) {
	return func(root string, args []string) (checkkit.Result, error) {
		g, err := ReadGrouping(root)
		if err != nil {
			return checkkit.Result{}, err
		}
		derived := DeriveLanguage(root, g, language)
		if slices.Contains(args, ModelFlag) {
			out := json.NewEncoder(os.Stderr)
			out.SetIndent("", "  ")
			if err := out.Encode(derived); err != nil {
				return checkkit.Result{}, err
			}
		}
		if len(derived.Errors) > 0 {
			return checkkit.Fail(len(derived.Units), derived.Errors...), nil
		}
		return checkkit.Pass(len(derived.Units)), nil
	}
}
