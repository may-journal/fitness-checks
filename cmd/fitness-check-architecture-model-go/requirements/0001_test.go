// Package requirements proves the architecture-model-go check's
// docs/requirements as a user meets them. Each test runs the installer at
// FITNESS_INSTALL in a copied example repo with a small architecture.
package requirements

import (
	"slices"
	"strings"
	"testing"

	"github.com/may-journal/fitness-checks/internal/acceptance"
)

type goModel = acceptance.Model

const acCheck = "architecture-model-go"

// TestMain keeps the host's git config out of every repo the tests make.
func TestMain(m *testing.M) { acceptance.Main(m) }

// modelOf runs the check with --model on files over happyRepo, expects a
// pass, and decodes the model it printed.
func modelOf(t *testing.T, files map[string]string) goModel {
	t.Helper()
	return acceptance.ModelOf(t, acCheck, files)
}

// goRepo is the architecture fixture as a Go module with two commands that
// both import src/store, while each reaches packages of its own.
func goRepo(rc string) map[string]string {
	return acceptance.With(acceptance.AcFixture(acceptance.AcRoot), map[string]string{
		".fitnessrc.json":            rc,
		"go.mod":                     "module example.com/app\n\ngo 1.26\n",
		"src/cmd/service/main.go":    "package main\n\nimport (\n\t\"example.com/app/src/formats/csv\"\n\t\"example.com/app/src/store\"\n)\n\nfunc main() { store.Save(); csv.Write() }\n",
		"src/cmd/worker/main.go":     "package main\n\nimport (\n\t\"example.com/app/src/lib/text\"\n\t\"example.com/app/src/store\"\n)\n\nfunc main() { store.Save(); text.Wrap() }\n",
		"src/store/store.go":         "package store\n\n// Save keeps a record.\nfunc Save() {}\n",
		"src/formats/csv/csv.go":     "package csv\n\n// Write writes CSV.\nfunc Write() {}\n",
		"src/formats/json/json.go":   "package json\n\n// Write writes JSON.\nfunc Write() {}\n",
		"src/lib/text/text.go":       "package text\n\nimport \"example.com/app/src/lib/text/wrap\"\n\n// Wrap wraps text.\nfunc Wrap() { wrap.Lines() }\n",
		"src/lib/text/wrap/wrap.go":  "package wrap\n\n// Lines wraps lines.\nfunc Lines() {}\n",
		"src/lib/text/wrap/wrap2.go": "package wrap\n",
	})
}

// regrouped sets both architecture keys.
const regrouped = `{"architecture": {"componentFolders": ["src/lib"], "groups": {"Formats": ["src/formats/*"]}}}` + "\n"

func Test0001_1(t *testing.T) {
	t.Parallel()
	t.Run("0001.1.1 --model prints units, edges and containers at their lines", func(t *testing.T) {
		t.Parallel()
		m := modelOf(t, goRepo("{}\n"))
		acceptance.WantIn(t, "unit", m.UnitLines(), "example.com/app/src/store src/store src/store/store.go:1", "example.com/app/src/cmd/worker src/cmd/worker src/cmd/worker/main.go:1")
		acceptance.WantIn(t, "edge", m.EdgeLines(), "src/cmd/service src/formats/csv src/cmd/service/main.go:4", "src/cmd/worker src/store src/cmd/worker/main.go:5", "src/lib/text src/lib/text/wrap src/lib/text/text.go:3")
		acceptance.WantIn(t, "container", m.ContainerLines(), "service Go command src/cmd/service/main.go:1", "worker Go command src/cmd/worker/main.go:1")
	})
	t.Run("0001.1.2 components sit in the container reaching them, or the shared group", func(t *testing.T) {
		t.Parallel()
		m := modelOf(t, goRepo("{}\n"))
		acceptance.WantIn(t, "component", m.ComponentLines(), "src/formats/csv service", "src/lib/text/wrap worker", "src/store Shared service,worker", "src/formats/json  ") // A command at the root reaches only what it imports.
		files := goRepo("{}\n")
		files["main.go"] = "package main\n\nimport \"example.com/app/src/store\"\n\nfunc main() { store.Save() }\n"
		m = modelOf(t, files)
		acceptance.WantIn(t, "component", m.ComponentLines(), ". app", "src/formats/csv service", "src/store Shared app,service,worker")
	})
	t.Run("0001.1.3 groups and component folders regroup units", func(t *testing.T) {
		t.Parallel()
		m := modelOf(t, goRepo(regrouped))
		acceptance.WantIn(t, "component", m.ComponentLines(), "Formats service", "src/lib/text worker", "src/store Shared service,worker")
		acceptance.WantIn(t, "component edge", m.ComponentEdgeLines(), "src/cmd/service Formats src/cmd/service/main.go:4", "src/cmd/worker src/lib/text src/cmd/worker/main.go:4")
		for _, c := range m.Components {
			if c.Name == "Formats" && !slices.Equal(c.Units, []string{"src/formats/csv", "src/formats/json"}) {
				t.Errorf("Formats folds %v, want both format folders", c.Units)
			}
		}
	})
	t.Run("0001.1.4 a go.work use naming no go.mod is listed", func(t *testing.T) {
		t.Parallel()
		files := goRepo("{}\n")
		files["go.work"] = "go 1.26\n\nuse (\n\t.\n\t./tools\n)\n"
		m := modelOf(t, files)
		acceptance.WantIn(t, "error", m.Errors, "go.work:5: go.work uses ./tools, which holds no go.mod")
		if len(m.Errors) != 1 {
			t.Errorf("errors = %q, want only the one", m.Errors)
		}
	})
	t.Run("0001.1.5 without --model no model prints", func(t *testing.T) {
		t.Parallel()
		out, code := acceptance.Fitness(t, acceptance.Example(t, "happyRepo", goRepo(regrouped)), nil, acCheck)
		acceptance.Sees(t, out, code, 0)
		acceptance.PassedWith(t, out, acCheck, "7")
		if strings.Contains(out, `"componentEdges"`) {
			t.Errorf("a run without --model printed the model:\n%s", out)
		}
	})
}
