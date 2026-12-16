package requirements

import (
	"strings"
	"testing"
)

func Test0003_1(t *testing.T) {
	t.Parallel()
	t.Run("0003.1.1 root and package journeys naming their own 0001 pass", func(t *testing.T) {
		t.Parallel()
		out, code := ajRun(t, ajMonorepo())
		sees(t, out, code, 0)
		passedWith(t, out, ajCheck, "4")
	})
	t.Run("0003.1.2 a package journey citing a step only the root chains fails at the package journey", func(t *testing.T) {
		t.Parallel()
		files := ajMonorepo()
		files[ajDoc] = acChained
		pkgView := ajPkg + ajView
		files[pkgView] = strings.Replace(files[pkgView], ajTagDone, "done[3 Record saved<br/>Req 0001.1.2]", 1)
		out, code := ajRun(t, files)
		sees(t, out, code, 1, pkgView+":19: no step 0001.1.2 in docs/requirements")
	})
	t.Run("0003.1.3 a package doc on no package step fails at the package journey", func(t *testing.T) {
		t.Parallel()
		files := ajMonorepo()
		files[ajPkg+ajDoc2] = strings.ReplaceAll(files[ajPkg+ajDoc], "0001", "0002")
		out, code := ajRun(t, files)
		sees(t, out, code, 1, ajPkg+strings.Replace(ajMissing, "%s", "0002", 1))
	})
}

// ajMonorepo is a monorepo whose root and package pkgs/app each hold the
// journey fixture and its requirement 0001.
func ajMonorepo() map[string]string {
	files := ajFixture()
	for path, body := range ajFixture() {
		files[ajPkg+path] = body
	}
	files[".fitnessrc.json"] = "{\"packages\": [\"pkgs/*\"]}\n"
	return files
}

// ajPkg is the package folder ajMonorepo copies the fixture into.
const ajPkg = "pkgs/app/"
