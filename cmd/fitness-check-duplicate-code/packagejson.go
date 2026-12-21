package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/may-journal/fitness-checks/internal/clonedetect"
	"github.com/may-journal/fitness-checks/internal/config"
	"github.com/may-journal/fitness-runner/go/pkg/lang/node"
)

// excusedProperties lists the package.json properties whose lines never
// count: the repo's list in an npm monorepo, else none.
func excusedProperties(root string) ([]string, error) {
	var c fileConfig
	if err := config.Read(root, &c); err != nil {
		return nil, err
	}
	if len(c.DuplicateCode.PackageJSONProperties) == 0 {
		return nil, nil
	}
	monorepo, err := isMonorepo(root)
	if !monorepo {
		return nil, err
	}
	return c.DuplicateCode.PackageJSONProperties, nil
}

// isMonorepo reports whether root's package.json declares workspaces, as a
// list or as an object with a packages list.
func isMonorepo(root string) (bool, error) {
	raw, err := os.ReadFile(filepath.Join(root, node.Manifest))
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var manifest struct {
		Workspaces any `json:"workspaces"`
	}
	if json.Unmarshal(raw, &manifest) != nil {
		return false, nil
	}
	if object, ok := manifest.Workspaces.(map[string]any); ok {
		manifest.Workspaces = object["packages"]
	}
	list, _ := manifest.Workspaces.([]any)
	return len(list) > 0, nil
}

// excusedLines are the 1-based lines of a package.json that hold no property
// off the list. With no list, or for any other file, it excuses none.
func excusedLines(rel, content string, listed []string) map[int]bool {
	if len(listed) == 0 || path.Base(rel) != node.Manifest {
		return nil
	}
	properties, err := propertiesIn(content)
	if err != nil {
		return nil
	}
	excused := map[int]bool{}
	for line := range strings.Count(content, "\n") + 1 {
		excused[line+1] = true
	}
	unlisted := slices.DeleteFunc(properties, func(p property) bool { return slices.Contains(listed, p.name) })
	maps.DeleteFunc(excused, func(line int, _ bool) bool {
		return slices.ContainsFunc(unlisted, func(p property) bool { return p.first <= line && line <= p.last })
	})
	return excused
}

// withoutLines drops the tokens on excused lines and closes the gap in the
// line numbers. The detector then judges the rest as if those lines were
// not there.
func withoutLines(tokens []clonedetect.Token, excused map[int]bool) []clonedetect.Token {
	if len(excused) == 0 {
		return tokens
	}
	var kept []clonedetect.Token
	for _, t := range tokens {
		if !excused[t.Line] {
			kept = append(kept, clonedetect.Token{Val: t.Val, Line: t.Line - linesAbove(t.Line, excused)})
		}
	}
	return kept
}

// linesAbove counts the excused lines above line.
func linesAbove(line int, excused map[int]bool) int {
	above := 0
	for l := range excused {
		if l < line {
			above++
		}
	}
	return above
}

// property is one top-level JSON property and the 1-based lines it spans.
type property struct {
	name        string
	first, last int
}

// propertiesIn lists the top-level properties of a JSON object in order.
func propertiesIn(content string) ([]property, error) {
	dec := json.NewDecoder(strings.NewReader(content))
	line := func() int { return strings.Count(content[:dec.InputOffset()], "\n") + 1 }
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	var out []property
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return nil, err
		}
		name, _ := key.(string)
		p := property{name: name, first: line()}
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			return nil, err
		}
		p.last = line()
		out = append(out, p)
	}
	return out, nil
}
