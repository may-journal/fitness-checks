package requirements

import (
	"testing"
)

func Test0002_1(t *testing.T) {
	t.Parallel()
	t.Run("0002.1.1 a package doc naming a package actor passes", func(t *testing.T) {
		t.Parallel()
		out, code := aaRun(t, inPackage(acFixture(acRoot)))
		sees(t, out, code, 0)
		passedWith(t, out, aaCheck, "1")
	})
	t.Run("0002.1.2 a package doc naming an undeclared role fails at the package context", func(t *testing.T) {
		t.Parallel()
		files := inPackage(acFixture(acRoot))
		files[pkgDir+acDoc] = acDocWith("Admin" + aaOpens)
		out, code := aaRun(t, files)
		sees(t, out, code, 1, pkgDir+acDoc+":16: Given \"Admin"+aaOpens+"\" starts with no actor; actors declared at "+pkgDir+aaContext+":3 are User")
	})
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
