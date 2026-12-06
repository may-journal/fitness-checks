package main

import (
	"errors"
	"slices"

	"github.com/may-journal/fitness-checks/internal/architecture"
	"github.com/may-journal/fitness-checks/internal/describe"
	"github.com/may-journal/fitness-checks/internal/packages"
	"github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

func main() {
	program.Main(docSource, checkkit.Check{
		Describe: describe.RepoCheck("architecture-journey"),
		Run:      run,
	})
}

// fixFlag rewrites the marked journey region from the requirement docs
// before the check judges.
const fixFlag = "--fix"

func run(root string, args []string) (checkkit.Result, error) {
	var loaded []judged
	var docs []string
	var failed error
	for _, dir := range packages.Roots() {
		j, err := load(root, dir, slices.Contains(args, fixFlag))
		failed = errors.Join(failed, err)
		loaded = append(loaded, j)
		docs = append(docs, j.docs...)
	}
	before := baseDocs(root, docs)
	var errs, notes []string
	files := 0
	for _, j := range loaded {
		found, noted := j.model.JourneyErrors()
		found = append(found, j.model.JourneyRegionErrors()...)
		for _, doc := range j.docs {
			found = append(found, docSections(root, before, doc)...)
		}
		errs, notes, files = append(errs, found...), append(notes, noted...), files+j.model.JourneyFiles()
	}
	return verdict(files, errs, notes), failed
}

// verdict passes with no errors and fails with any, carrying the notes.
func verdict(files int, errs, notes []string) checkkit.Result {
	result := checkkit.Pass(files)
	if len(errs) > 0 {
		result = checkkit.Fail(files, errs...)
	}
	result.Info = notes
	return result
}

// judged is the journey model of one package root and the journey docs it holds.
type judged struct {
	model architecture.Model
	docs  []string
}

// load reads the journey view of the package root dir with its own docs,
// rewriting its marked region first when fix is set. A region that cannot
// be rewritten loads nothing.
func load(root, dir string, fix bool) (judged, error) {
	if fix {
		if err := architecture.RewriteJourneyRegion(root, dir); err != nil {
			return judged{}, err
		}
	}
	model, err := architecture.LoadJourney(root, dir)
	return judged{model, journeyDocs(dir, model.Files)}, err
}
