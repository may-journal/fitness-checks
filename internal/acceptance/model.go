package acceptance

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// Model is the --model output a test reads back.
type Model struct {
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

// ModelOf runs the check named check with --model on files over happyRepo
// and decodes the model it printed. It expects a pass, or a fail when the
// model lists errors.
func ModelOf(t *testing.T, check string, files map[string]string) Model {
	t.Helper()
	out, code := Fitness(t, Example(t, "happyRepo", files), nil, check, "--model")
	start := strings.Index(out, "{\n  \"modules\"")
	var m Model
	if start < 0 {
		t.Fatalf("no model printed:\n%s", out)
	}
	if err := json.NewDecoder(strings.NewReader(out[start:])).Decode(&m); err != nil {
		t.Fatalf("model does not decode: %v\n%s", err, out)
	}
	want := 0
	if len(m.Errors) > 0 {
		want = 1
	}
	Sees(t, out, code, want)
	return m
}

// WantIn asserts every want is one of the lines.
func WantIn(t *testing.T, what string, lines []string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !slices.Contains(lines, w) {
			t.Errorf("no %s %q in:\n%s", what, w, strings.Join(lines, "\n"))
		}
	}
}

func (m Model) UnitLines() (lines []string) {
	for _, u := range m.Units {
		lines = append(lines, u.Name+" "+u.Path+" "+u.At)
	}
	return lines
}

func (m Model) EdgeLines() (lines []string) {
	for _, e := range m.Edges {
		lines = append(lines, e.From+" "+e.To+" "+e.At)
	}
	return lines
}

func (m Model) ContainerLines() (lines []string) {
	for _, c := range m.Containers {
		lines = append(lines, c.Name+" "+c.Kind+" "+c.At)
	}
	return lines
}

// ComponentLines name each component, its container and, when shared or
// unreached, who reaches it.
func (m Model) ComponentLines() (lines []string) {
	for _, c := range m.Components {
		line := c.Name + " " + c.Container
		if len(c.ReachedBy) != 1 {
			line += " " + strings.Join(c.ReachedBy, ",")
		}
		lines = append(lines, line)
	}
	return lines
}

func (m Model) ComponentEdgeLines() (lines []string) {
	for _, e := range m.ComponentEdges {
		lines = append(lines, e.From+" "+e.To+" "+e.At)
	}
	return lines
}
