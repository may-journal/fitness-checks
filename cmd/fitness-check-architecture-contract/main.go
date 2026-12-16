package main

import (
	"sync"

	"github.com/may-journal/fitness-checks/internal/architecture"
	"github.com/may-journal/fitness-checks/internal/config"
	"github.com/may-journal/fitness-checks/internal/describe"
	"github.com/may-journal/fitness-checks/internal/packages"
	"github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
)

func main() {
	program.Configured(docSource, config.Keys(fileConfig{}, configSource), checkkit.Check{
		Describe: describe.RepoCheck("architecture-contract"),
		Run:      run,
	})
}

// run judges the repo root's views, then each package root's own views
// against its own requirement docs.
func run(root string, _ []string) (checkkit.Result, error) {
	model, err := architecture.Load(root)
	if err != nil {
		return checkkit.Result{}, err
	}
	code := sync.OnceValue(func() map[string][]string { return architecture.ProductCode(root) })
	res := verdictAt(root, packages.Root, model, code)
	for _, dir := range packages.Roots()[1:] {
		pkg, err := architecture.LoadPackage(root, dir)
		if err != nil {
			return checkkit.Result{}, err
		}
		res = merge(res, packageVerdict(root, dir, pkg, model, code))
	}
	return res, nil
}

// packageVerdict judges a package root's own views. A package without
// views passes when root views cover its code, or a scoped run skips it.
func packageVerdict(root, dir string, pkg, top architecture.Model, code func() map[string][]string) checkkit.Result {
	if len(pkg.Files) == 0 && (len(top.Files) > 0 || architecture.Untouched(dir)) {
		return checkkit.Pass(0)
	}
	return verdictAt(root, dir, pkg, code)
}

// merge adds b's files and findings to a.
func merge(a, b checkkit.Result) checkkit.Result {
	files := a.FilesChecked + max(b.FilesChecked, 0)
	if errs := append(a.Errors, b.Errors...); len(errs) > 0 {
		return checkkit.Fail(files, errs...)
	}
	return checkkit.Pass(files)
}

// verdictAt judges the views a model of the root dir read. code lists
// product files by owning root, read only when a root has no views.
func verdictAt(root, dir string, model architecture.Model, code func() map[string][]string) checkkit.Result {
	if len(model.Files) == 0 {
		return noViews(root, dir, code)
	}
	if len(model.Errors) > 0 {
		return checkkit.Fail(len(model.Files), model.Errors...)
	}
	return checkkit.Pass(len(model.Files))
}

// noViews passes a root without product code and fails one with it, since
// its code then has no architecture. A scoped run whose changes cannot move
// the views passes with zero files, as it judges none.
func noViews(root, dir string, byRoot func() map[string][]string) checkkit.Result {
	if architecture.Unmoved(root) {
		return checkkit.Pass(0)
	}
	code := byRoot()[dir]
	if len(code) == 0 {
		return checkkit.Pass(0)
	}
	docs := packages.Join(dir, "docs/architecture/")
	where := docs + " or " + packages.Join(dir, "architecture/")
	if dir != packages.Root {
		where += ", or once for the whole repo to docs/architecture/"
	}
	return checkkit.Fail(len(code), docs+" has no views, but product code such as "+code[0]+" needs them; add the five views to "+where+": "+
		"actors (01-system-context.md), containers (02-containers.md), components (03-components.md), "+
		"code (04-code.md), and journey (05-user-journey.md)")
}
