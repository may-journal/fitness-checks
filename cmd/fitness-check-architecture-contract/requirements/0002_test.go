package requirements

import (
	"strings"
	"testing"
)

func Test0002_1(t *testing.T) {
	t.Parallel()
	t.Run("0002.1.1 a package's own views and docs pass", func(t *testing.T) {
		t.Parallel()
		out, code := acRun(t, inPackage(acFixture(acRoot)))
		sees(t, out, code, 0)
		passedWith(t, out, acCheck, "5")
	})
	t.Run("0002.1.2 a package view citing a doc outside the package fails", func(t *testing.T) {
		t.Parallel()
		files := inPackage(acFixture(acRoot))
		files[acDoc] = files[pkgDir+acDoc]
		delete(files, pkgDir+acDoc)
		out, code := acRun(t, files)
		sees(t, out, code, 1, pkgDir+acRoot+acJourney, "unresolved requirement 0001 in docs/requirements")
		files = inPackage(acFixture(acRoot))
		files[acDoc] = files[pkgDir+acDoc]
		view := pkgDir + acRoot + acJourney
		files[view] = strings.Replace(files[view], "](../docs/requirements/", "](../../../docs/requirements/", 1)
		out, code = acRun(t, files)
		sees(t, out, code, 1, "requirement link "+acDoc+" leaves its root")
	})
}

func Test0002_2(t *testing.T) {
	t.Parallel()
	t.Run("0002.2.1 package code without views passes under root views", func(t *testing.T) {
		t.Parallel()
		files := with(acFixture(acRoot), pkgLib)
		out, code := acRun(t, files)
		sees(t, out, code, 0)
		passedWith(t, out, acCheck, "5")
	})
	t.Run("0002.2.2 package code with no views anywhere fails naming the package folder", func(t *testing.T) {
		t.Parallel()
		out, code := acRun(t, pkgLib)
		sees(t, out, code, 1, "pkgs/lib/docs/architecture/ has no views, but product code such as pkgs/lib/lib.go needs them")
	})
}

// pkgLib is a monorepo package pkgs/lib with product code, a tool config
// at its top, and no views.
var pkgLib = map[string]string{
	".fitnessrc.json":           "{\"packages\": [\"pkgs/*\"]}\n",
	"pkgs/lib/go.mod":           "module example.com/lib\n\ngo 1.22\n",
	"pkgs/lib/lib.go":           "// Package lib adds numbers.\npackage lib\n",
	"pkgs/lib/eslint.config.js": "export default [];\n",
}

// pkgDir is the monorepo package the package tests put an architecture in.
const pkgDir = "pkgs/app/"

// inPackage moves files into package pkgs/app of a monorepo whose
// .fitnessrc.json names pkgs/*, each link still leading where it led.
func inPackage(files map[string]string) map[string]string {
	out := map[string]string{".fitnessrc.json": "{\"packages\": [\"pkgs/*\"]}\n"}
	for path, body := range files {
		out[pkgDir+path] = body
	}
	return out
}
