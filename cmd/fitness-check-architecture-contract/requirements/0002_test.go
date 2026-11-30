package requirements

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// goModel is the --model output a test reads back.
type goModel struct {
	Units []struct {
		Name, Path, At string
	}
	Edges []struct {
		From, To, At string
	}
	Containers []struct {
		Name, Kind, At string
		Paths          []string
	}
	Components []struct {
		Name, Container, At string
		Units, ReachedBy    []string
	}
	ComponentEdges []struct {
		From, To, At string
	}
	Errors []string
}

// goRepo is the architecture fixture as a Go module with two commands that
// both import src/store, while each reaches packages of its own.
func goRepo(rc string) map[string]string {
	return with(acFixture(acRoot), map[string]string{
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

func Test0002_1(t *testing.T) {
	t.Parallel()
	t.Run("0002.1.1 --model prints units, edges and containers at their lines", func(t *testing.T) {
		t.Parallel()
		m := modelOf(t, goRepo("{}\n"))
		wantIn(t, "unit", m.unitLines(), "example.com/app/src/store src/store src/store/store.go:1", "example.com/app/src/cmd/worker src/cmd/worker src/cmd/worker/main.go:1")
		wantIn(t, "edge", m.edgeLines(), "src/cmd/service src/formats/csv src/cmd/service/main.go:4", "src/cmd/worker src/store src/cmd/worker/main.go:5", "src/lib/text src/lib/text/wrap src/lib/text/text.go:3")
		wantIn(t, "container", m.containerLines(), "service Go command src/cmd/service/main.go:1", "worker Go command src/cmd/worker/main.go:1")
	})
	t.Run("0002.1.2 components sit in the container reaching them, or the shared group", func(t *testing.T) {
		t.Parallel()
		m := modelOf(t, goRepo("{}\n"))
		wantIn(t, "component", m.componentLines(), "src/formats/csv service", "src/lib/text/wrap worker", "src/store Shared service,worker", "src/formats/json  ")		// A command at the root reaches only what it imports.
		files := goRepo("{}\n")
		files["main.go"] = "package main\n\nimport \"example.com/app/src/store\"\n\nfunc main() { store.Save() }\n"
		m = modelOf(t, files)
		wantIn(t, "component", m.componentLines(), ". app", "src/formats/csv service", "src/store Shared app,service,worker")
	})
	t.Run("0002.1.3 groups and component folders regroup units", func(t *testing.T) {
		t.Parallel()
		m := modelOf(t, goRepo(regrouped))
		wantIn(t, "component", m.componentLines(), "Formats service", "src/lib/text worker", "src/store Shared service,worker")
		wantIn(t, "component edge", m.componentEdgeLines(), "src/cmd/service Formats src/cmd/service/main.go:4", "src/cmd/worker src/lib/text src/cmd/worker/main.go:4")
		for _, c := range m.Components {
			if c.Name == "Formats" && !slices.Equal(c.Units, []string{"src/formats/csv", "src/formats/json"}) {
				t.Errorf("Formats folds %v, want both format folders", c.Units)
			}
		}
	})
	t.Run("0002.1.4 a pattern or go.work use naming nothing is listed", func(t *testing.T) {
		t.Parallel()
		files := goRepo(`{"architecture": {"groups": {"Plugins": ["src/plugins/*"]}}}` + "\n")
		files["go.work"] = "go 1.26\n\nuse (\n\t.\n\t./tools\n)\n"
		m := modelOf(t, files)
		wantIn(t, "error", m.Errors, ".fitnessrc.json: architecture.groups.Plugins names src/plugins/*, which matches no package or product folder", "go.work:5: go.work uses ./tools, which holds no go.mod")
		if len(m.Errors) != 2 {
			t.Errorf("errors = %q, want only the two", m.Errors)
		}
	})
	t.Run("0002.1.5 without --model no model prints", func(t *testing.T) {
		t.Parallel()
		out, code := acRun(t, goRepo(regrouped))
		sees(t, out, code, 0)
		passedWith(t, out, acCheck, "5")
		if strings.Contains(out, `"componentEdges"`) {
			t.Errorf("a run without --model printed the model:\n%s", out)
		}
	})
}

// modelOf runs the check with --model on files over happyRepo, expects a
// pass, and decodes the model it printed.
func modelOf(t *testing.T, files map[string]string) goModel {
	t.Helper()
	out, code := fitness(t, example(t, "happyRepo", files), nil, acCheck, "--model")
	sees(t, out, code, 0)
	start := strings.Index(out, "{\n  \"modules\"")
	var m goModel
	if start < 0 {
		t.Fatalf("no model printed:\n%s", out)
	}
	if err := json.NewDecoder(strings.NewReader(out[start:])).Decode(&m); err != nil {
		t.Fatalf("model does not decode: %v\n%s", err, out)
	}
	return m
}

// wantIn asserts every want is one of the lines.
func wantIn(t *testing.T, what string, lines []string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !slices.Contains(lines, w) {
			t.Errorf("no %s %q in:\n%s", what, w, strings.Join(lines, "\n"))
		}
	}
}

func (m goModel) unitLines() (lines []string) {
	for _, u := range m.Units {
		lines = append(lines, u.Name+" "+u.Path+" "+u.At)
	}
	return lines
}

func (m goModel) edgeLines() (lines []string) {
	for _, e := range m.Edges {
		lines = append(lines, e.From+" "+e.To+" "+e.At)
	}
	return lines
}

func (m goModel) containerLines() (lines []string) {
	for _, c := range m.Containers {
		lines = append(lines, c.Name+" "+c.Kind+" "+c.At)
	}
	return lines
}

// componentLines name each component, its container and, when shared or
// unreached, who reaches it.
func (m goModel) componentLines() (lines []string) {
	for _, c := range m.Components {
		line := c.Name + " " + c.Container
		if len(c.ReachedBy) != 1 {
			line += " " + strings.Join(c.ReachedBy, ",")
		}
		lines = append(lines, line)
	}
	return lines
}

func (m goModel) componentEdgeLines() (lines []string) {
	for _, e := range m.ComponentEdges {
		lines = append(lines, e.From+" "+e.To+" "+e.At)
	}
	return lines
}
