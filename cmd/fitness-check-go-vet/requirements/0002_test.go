package requirements

import (
	"os"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

func Test0002_1(t *testing.T) {
	t.Parallel()
	t.Run("0002.1.1 a repo with nothing changed passes again without running go vet", func(t *testing.T) {
		t.Parallel()
		out, code, runs := goVetTwice(t, goVetModule("api", goVetClean))
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		acceptance.PassedWith(t, out, "go-vet", "1")
		goVetRan(t, runs, 1)
	})
	t.Run("0002.1.2 a change to go.sum, a Go setting or a Go file is vetted again", func(t *testing.T) {
		t.Parallel()
		r := acceptance.NewRerun(t, "go-vet", goVetModule("api", goVetClean))
		r.Fitness(t)
		acceptance.Write(t, r.Repo, map[string]string{"api/go.sum": goVetSum})
		out, code := r.Fitness(t)
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		goVetRan(t, r.Judged("vet"), 2)
		acceptance.MustDo(t, os.WriteFile(r.Settings, []byte("GOFLAGS=-mod=mod\n"), 0o644))
		out, code = r.Fitness(t)
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		goVetRan(t, r.Judged("vet"), 3)
		acceptance.Write(t, r.Repo, goVetModule("api", goVetBad))
		out, code = r.Fitness(t)
		acceptance.Sees(t, out, code, 1, "✖ api: "+goVetFinding)
		goVetRan(t, r.Judged("vet"), 4)
	})
	t.Run("0002.1.3 a repo that failed is vetted again", func(t *testing.T) {
		t.Parallel()
		out, code, runs := goVetTwice(t, goVetModule("api", goVetBad))
		acceptance.Sees(t, out, code, 1, "✖ api: "+goVetFinding)
		goVetRan(t, runs, 2)
	})
	t.Run("0002.1.4 a CI run vets every time", func(t *testing.T) {
		t.Parallel()
		r := acceptance.NewRerun(t, "go-vet", goVetModule("api", goVetClean), "CI=true")
		r.Fitness(t)
		out, code := r.Fitness(t)
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		goVetRan(t, r.Judged("vet"), 2)
	})
}

func Test0002_2(t *testing.T) {
	t.Parallel()
	t.Run("0002.2.1 a changed environment variable is vetted again", func(t *testing.T) {
		t.Parallel()
		r := acceptance.NewRerun(t, "go-vet", goVetModule("api", goVetClean))
		r.Fitness(t)
		out, code := r.Fitness(t, "APP_MODE=other")
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		goVetRan(t, r.Judged("vet"), 2)
	})
	t.Run("0002.2.2 a file that changed while go vet ran is vetted again as it was", func(t *testing.T) {
		t.Parallel()
		r := acceptance.NewRerun(t, "go-vet", acceptance.With(goVetModule("api", goVetClean), map[string]string{"api/notes.go": "package m\n"}))
		r.During(t, "vet", "echo '// second' >> notes.go\n")
		r.Fitness(t)
		r.During(t, "vet", "")
		acceptance.Write(t, r.Repo, map[string]string{"api/notes.go": "package m\n"})
		out, code := r.Fitness(t)
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		goVetRan(t, r.Judged("vet"), 2)
	})
	t.Run("0002.2.3 a module replaced by a folder outside the repo is vetted on every run", func(t *testing.T) {
		t.Parallel()
		dep := t.TempDir()
		acceptance.Write(t, dep, map[string]string{"go.mod": "module example.com/dep\n\ngo 1.21\n", "dep.go": "package dep\n\nfunc F() int { return 1 }\n"})
		out, code, runs := goVetTwice(t, map[string]string{
			"api/go.mod": goVetMod + "\nrequire example.com/dep v0.0.0\n\nreplace example.com/dep => " + dep + "\n",
			"api/m.go":   "package m\n\nimport \"example.com/dep\"\n\nfunc G() int { return dep.F() }\n",
		})
		acceptance.Sees(t, out, code, 0, "All 1 checks passed")
		goVetRan(t, runs, 2)
	})
}

// goVetTwice runs go-vet twice on a repo holding module. It returns what the
// second run printed, its exit code, and how often go vet ran.
func goVetTwice(t *testing.T, module map[string]string) (out string, code, runs int) {
	t.Helper()
	r := acceptance.NewRerun(t, "go-vet", module)
	r.Fitness(t)
	out, code = r.Fitness(t)
	return out, code, r.Judged("vet")
}

// goVetRan fails the test unless go vet ran want times.
func goVetRan(t *testing.T, runs, want int) {
	t.Helper()
	if runs != want {
		t.Errorf("go vet ran %d times, want %d", runs, want)
	}
}

// cspell:ignore Sgzr

// goVetSum is a go.sum line for a module the vetted module never imports.
const goVetSum = "github.com/google/uuid v1.6.0 h1:NIvaJDMOsjHA8n1jAhLSgzrAzy1Hgr+hNrb57e+94F0=\n"

// goVetClean is Go source go vet accepts.
const goVetClean = "package m\n\nfunc F() int { return 1 }\n"
