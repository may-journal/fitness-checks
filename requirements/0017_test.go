package requirements

import (
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

func Test0017_1(t *testing.T) {
	t.Parallel()
	files := inPackage(acceptance.AcFixture(acceptance.AcRoot))
	out, code := fitness(t, example(t, "happyRepo", files), nil, "--all", "--policy=external", "--checks=architecture-contract,architecture-actors")
	sees(t, out, code, 0)
	acceptance.PassedWith(t, out, "architecture-contract", "5")
	acceptance.PassedWith(t, out, "architecture-actors", "1")
	files[pkgDir+acDoc] = acceptance.AcDocWith("Admin opens the app")
	out, code = fitness(t, example(t, "happyRepo", files), nil, "--all", "--policy=external", "--checks=architecture-contract,architecture-actors")
	sees(t, out, code, 1, pkgDir+acDoc+":16: Given \"Admin opens the app\" starts with no actor")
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
