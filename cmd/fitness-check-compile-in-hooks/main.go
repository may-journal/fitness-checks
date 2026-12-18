// cspell:ignore xcconfig xcscheme

package main

import (
	"os"

	"github.com/may-journal/fitness-checks/internal/config"
	"github.com/may-journal/fitness-checks/internal/describe"
	"github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

// main builds the repo in the hooks. A build takes longer than the fast
// stage's 60 s total allows a cold cache, so the check sits in the tests stage.
func main() {
	d := describe.RepoCheck("compile-in-hooks")
	d.Stage = checkkit.StageTests
	d.Files = sourceFiles
	program.Configured(docSource, config.Keys(defaults, configSource), checkkit.Check{Describe: d, Run: run})
}

// sourceFiles matches the files a build or a workflow parse reads. They are
// the Go, TypeScript and Swift sources, manifests and projects, the
// workflows, and the config.
const sourceFiles = `\.(go|ts|tsx|mts|cts|swift|pbxproj|xcconfig|xcscheme|plist|ya?ml)$|` +
	`(^|/)(go\.mod|go\.sum|package\.json|tsconfig[^/]*\.json|Package\.resolved|\.fitnessrc\.json)$`

// run builds Debug in the commit hook. Any other run, such as the push
// hook's, adds the Release build and the workflow parse.
func run(root string, _ []string) (checkkit.Result, error) {
	var c fileConfig
	if err := config.Read(root, &c); err != nil {
		return checkkit.Result{}, err
	}
	commit := os.Getenv("FITNESS_INTERNAL_HOOK") == "pre-commit"
	v, err := judge(root, c.Compile, commit)
	if err != nil {
		return checkkit.Result{}, err
	}
	res := checkkit.Pass(v.judged)
	if len(v.errs) > 0 {
		res = checkkit.Fail(v.judged, v.errs...)
	}
	res.Info = v.notes
	return res, nil
}

// judge runs the builds and the workflow parse a run calls for.
func judge(root string, c compileConfig, commit bool) (verdict, error) {
	var v verdict
	if os.Getenv("GITHUB_ACTIONS") == "true" {
		v.notes = append(v.notes, "builds did not run (GitHub Actions builds in the repo's own workflows)")
	} else if built, err := runBuilds(root, planned(root, c, commit)); err != nil {
		return verdict{}, err
	} else {
		v.add(built)
	}
	if !commit {
		v.add(parseWorkflows(root))
	}
	return v, nil
}

// planned are the builds a run calls for: Debug, and Release too outside the
// commit hook.
func planned(root string, c compileConfig, commit bool) []build {
	builds := labeled(debugLabel, debugBuilds(root, c.Debug))
	if commit {
		return builds
	}
	return append(builds, labeled(releaseLabel, releaseBuilds(root, c.Release))...)
}

// verdict gathers what each step found.
type verdict struct {
	// errs are the lines that block the commit or push.
	errs []string
	// notes say what did not run, and why.
	notes []string
	// judged counts the builds run and workflow files parsed.
	judged int
}

// add folds one step's verdict into v.
func (v *verdict) add(step verdict) {
	v.errs = append(v.errs, step.errs...)
	v.notes = append(v.notes, step.notes...)
	v.judged += step.judged
}
