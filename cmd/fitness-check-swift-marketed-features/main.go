package main

import (
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/may-journal/fitness-checks/internal/findings"
	"github.com/may-journal/fitness-checks/internal/match"
	"github.com/may-journal/fitness-checks/internal/packages"
	sharedProgram "github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-checks/internal/requirement"
	"github.com/may-journal/fitness-runner/go/check"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
	"github.com/may-journal/fitness-runner/go/pkg/lang"
	"github.com/may-journal/fitness-runner/go/pkg/lang/langs"
	"github.com/may-journal/fitness-runner/go/pkg/lang/swift"
)

// releasesDir is the folder of a package root that holds its release files.
const releasesDir = "marketing/releases"

// Rule is the check.
var Rule = check.Check{
	Files: `(^|/)marketing/releases/[^/]+\.json$|(^|/)docs/requirements/.+\.md$|\.swift$`,
	Run:   run,
}

func main() { sharedProgram.Main(docSource, program()) }

// program is the check as its own program, which only a repo with Swift needs.
func program() checkkit.Check {
	c := Rule.Shared()
	c.Describe.Needs = match.Exts(swift.Ext)
	return c
}

// run judges every release file even in a scoped run, as an edit to a doc
// or test can leave a feature unproven.
func run(ctx *check.Context) (check.Result, error) {
	roots := packages.Roots()
	var apps []app
	for _, root := range roots {
		if files := releaseFiles(ctx, root); len(files) > 0 {
			apps = append(apps, app{root: root, releases: files})
		}
	}
	if len(apps) == 0 {
		return check.Pass(0), nil
	}
	return judgeApps(ctx, roots, apps)
}

// releaseFiles lists the release files of the package at root.
func releaseFiles(ctx *check.Context, root string) []string {
	return slices.DeleteFunc(ctx.Files(".json"), func(file string) bool {
		return path.Dir(file) != packages.Join(root, releasesDir)
	})
}

// app is one package root that has release files, with what proves them.
type app struct {
	root     string
	releases []string
	// docs are its requirement docs. Their numbers and requirements are such as 0102 and 0102.1.
	docs                  []string
	numbers, requirements map[string]bool
	// tests holds the tests of each requirement.
	tests map[string][]lang.Test
}

// judgeApps judges each app on its own docs and tests.
func judgeApps(ctx *check.Context, roots []string, apps []app) (check.Result, error) {
	scan, err := lang.ScanTests(ctx.Root, langs.All)
	if err != nil {
		return check.Result{}, err
	}
	code, err := readCode(ctx)
	if err != nil {
		return check.Result{}, err
	}
	j := judge{ctx: ctx, code: code}
	for _, a := range apps {
		a.docs = packages.Owned(roots, a.root, requirement.DocPaths(ctx.Root, roots))
		a.tests = testsOf(roots, a.root, scan.Tests)
		if err := j.app(a); err != nil {
			return check.Result{}, err
		}
	}
	res := check.Found(j.files, j.found...)
	res.Info = j.notes
	return res, nil
}

// testsOf groups the Swift tests that the package at root owns by requirement.
// Tests in another language run no app, so none of them can name a moment.
func testsOf(roots []string, root string, all []lang.ModuleTest) map[string][]lang.Test {
	tests := map[string][]lang.Test{}
	for _, t := range all {
		if strings.HasSuffix(t.File, swift.Ext) && t.ID != "" && packages.Of(roots, t.File) == root {
			tests[t.ID] = append(tests[t.ID], t.Test)
		}
	}
	return tests
}

// judge collects what is wrong with each app.
type judge struct {
	ctx   *check.Context
	code  code
	files int
	found []check.Finding
	notes []string
}

// app judges a's release files and use cases. A doc that cannot be read leaves
// its IDs unknown, so the app is named in a note instead.
func (j *judge) app(a app) error {
	docs, _, skipped := requirement.Load(j.ctx.Root, a.docs)
	if len(skipped) > 0 {
		j.notes = append(j.notes, skipped...)
		return nil
	}
	a.numbers, a.requirements = map[string]bool{}, map[string]bool{}
	for _, d := range docs {
		a.numbers[d.ID] = true
		for _, one := range d.Acceptances {
			a.requirements[one.ID] = true
		}
	}
	j.files += len(a.releases) + len(a.docs)
	return j.read(a)
}

// read reads each release file and doc of a, and judges what it holds.
func (j *judge) read(a app) error {
	for _, file := range slices.Concat(a.releases, a.docs) {
		text, err := j.ctx.Read(file)
		if err != nil {
			return err
		}
		if slices.Contains(a.releases, file) {
			j.release(a, file, text)
		} else {
			j.parts(a, file, text)
		}
	}
	return nil
}

// fails adds a finding at line of file.
func (j *judge) fails(file string, line int, rule, message, fix string) {
	j.found = append(j.found, findings.At(file, line, findings.Problem{Rule: rule, Message: message, Fix: fix}))
}

// release judges the keys of a release file, then each feature it shows.
func (j *judge) release(a app, file, text string) {
	top, err := parse(text)
	if err != nil {
		j.fails(file, top.line, "release-file", fmt.Sprintf("the release file is no JSON: %v", err), "write it as JSON")
		return
	}
	j.strays(file, unknown(top, releaseKeys))
	if top.has("website") {
		j.website(file, "website", top.at("website"), website)
	}
	j.features(a, file, top.at("features"))
}

// features judges the list of features a release file has.
func (j *judge) features(a app, file string, features node) {
	if features.opens != '[' {
		j.fails(file, features.line, "release-file", "the release file has no list of features", "give it a `features` list")
	}
	for _, feature := range features.items {
		j.feature(a, file, feature)
	}
}

// strays adds a finding for each key that nothing defines.
func (j *judge) strays(file string, found []stray) {
	for _, one := range found {
		j.fails(file, one.line, "unknown-key", fmt.Sprintf("a release file has no key %q here", one.name), "use one of "+one.known)
	}
}

// feature judges one feature: a doc defines its requirement, a test proves
// that, and the test names its moment.
func (j *judge) feature(a app, file string, feature node) {
	id, moment := feature.at("requirement"), feature.at("moment")
	tests := a.tests[id.text]
	switch {
	case !a.requirements[id.text]:
		j.fails(file, id.line, "unknown-requirement", fmt.Sprintf("no requirement doc defines %q, so it is missing or was removed", id.text),
			"name a requirement the docs hold, such as 0102.1, or drop the feature")
	case len(tests) == 0:
		j.fails(file, id.line, "untested-requirement", id.text+" has no Swift test, so nothing proves this feature", "add its test, or drop the feature")
	default:
		j.moment(file, id.text, moment, j.code.names(tests))
	}
}

// moment judges the moment of a feature by what its requirement's tests name.
func (j *judge) moment(file, id string, moment node, named names) {
	switch {
	case named.said[moment.text]:
	case named.open && moment.text != "":
		j.notes = append(j.notes, fmt.Sprintf("%s:%d: the test of %s names a moment through other code, so only a capture can tell that it names %q",
			file, moment.line, id, moment.text))
	default:
		j.fails(file, moment.line, "unnamed-moment", fmt.Sprintf("the test of %s never names the moment %q", id, moment.text),
			"name it in that test, or use a moment the test names")
	}
}
