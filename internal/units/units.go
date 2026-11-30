// Package units is the language-neutral layout each
// internal/lang/<language>/layout reader fills from its language's build
// files. It holds the modules they declare, each package folder as one
// unit, and the imports between units. The architecture model regroups
// units into components.
package units

import (
	"encoding/json"
	"fmt"
	"path"
	"slices"
	"sort"
	"strings"

	"github.com/may-journal/fitness-runner/go/pkg/codemodel"
)

// Location is a one-based line in tracked repository content. It prints
// and encodes as path:line, the form a reader follows to the proof.
type Location struct {
	Path string
	Line int
}

func (l Location) String() string { return fmt.Sprintf("%s:%d", l.Path, l.Line) }

// MarshalJSON writes the location as one path:line string.
func (l Location) MarshalJSON() ([]byte, error) { return json.Marshal(l.String()) }

// Module is one build module a manifest declares, such as a go.mod
// module. At is the manifest line that names it.
type Module struct {
	Name string   `json:"name"`
	Path string   `json:"path"`
	At   Location `json:"at"`
}

// Unit is one package folder of a module. Name is what code imports it
// by, Module is its module's folder, and At is the line making it a
// package.
type Unit struct {
	Language string   `json:"language"`
	Name     string   `json:"name"`
	Path     string   `json:"path"`
	Module   string   `json:"module"`
	At       Location `json:"at"`
}

// Edge is one unit or component reaching another, by path or name, with
// the first source line that proves it.
type Edge struct {
	From string   `json:"from"`
	To   string   `json:"to"`
	At   Location `json:"at"`
}

// Layout is what one or more readers read. Units sit in path order, edges
// in the order their proofs are read, and Errors name unreadable evidence.
type Layout struct {
	Modules []Module `json:"modules"`
	Units   []Unit   `json:"units"`
	Edges   []Edge   `json:"edges"`
	Errors  []string `json:"errors"`
}

// Reader reads one language's layout from the repository as the view
// readers see it.
type Reader struct {
	// Language names the language, as its units carry it.
	Language string
	// Read lists the language's modules, units and edges.
	Read func(repo codemodel.Repo) Layout
}

// Read joins the layouts of every reader, in reader order, with the units
// sorted by path.
func Read(repo codemodel.Repo, readers []Reader) Layout {
	var all Layout
	for _, r := range readers {
		l := r.Read(repo)
		all.Modules = append(all.Modules, l.Modules...)
		all.Units = append(all.Units, l.Units...)
		all.Edges = append(all.Edges, l.Edges...)
		all.Errors = append(all.Errors, l.Errors...)
	}
	sort.SliceStable(all.Units, func(i, j int) bool { return all.Units[i].Path < all.Units[j].Path })
	return all
}

// Edges turns references into one edge per pair of distinct units, proved
// by the first reference read between them. Each end is the unit that
// most closely holds the reference's file or target.
func Edges(units []Unit, refs []codemodel.Reference) []Edge {
	var edges []Edge
	seen := map[[2]string]bool{}
	for _, r := range refs {
		from, to := Owner(units, path.Dir(r.At.Path)), Owner(units, r.To)
		key := [2]string{from, to}
		if from == to || seen[key] || slices.Contains(key[:], "") {
			continue
		}
		seen[key] = true
		edges = append(edges, Edge{From: from, To: to, At: Location(r.At)})
	}
	return edges
}

// Owner is the path of the unit whose folder is p or most closely holds
// it, or "" when no unit does.
func Owner(units []Unit, p string) string {
	best := ""
	for _, u := range units {
		if Holds(u.Path, p) && len(u.Path) >= len(best) {
			best = u.Path
		}
	}
	return best
}

// Holds reports whether folder is p or one of its parents; the root "."
// holds every path.
func Holds(folder, p string) bool {
	return folder == "." || folder == p || strings.HasPrefix(p, folder+"/")
}
