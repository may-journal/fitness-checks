package architecture

import (
	"path"
	"slices"
	"strings"

	"github.com/may-journal/fitness-checks/internal/lang/golang/layout"
	javaLayout "github.com/may-journal/fitness-checks/internal/lang/java/layout"
	node "github.com/may-journal/fitness-checks/internal/lang/node/layout"
	swiftLayout "github.com/may-journal/fitness-checks/internal/lang/swift/layout"
	"github.com/may-journal/fitness-checks/internal/units"
	"github.com/may-journal/fitness-runner/go/pkg/runtimes"
	"github.com/may-journal/fitness-runner/go/pkg/walkfs"
)

// layoutReaders are the languages whose own files name units, in the
// order their units join the model.
var layoutReaders = []units.Reader{layout.Reader, node.Reader, swiftLayout.Reader, javaLayout.Reader}

// derivedRuntimes adds the runtimes a layout reader reads to the language
// modules' readers, such as a Swift package's executable targets.
var derivedRuntimes = append([]runtimes.Reader{swiftLayout.Runtime}, readers...)

// readersOf is the layout reader of the language, or all of them for "".
func readersOf(language string) []units.Reader {
	if language == "" {
		return layoutReaders
	}
	return slices.DeleteFunc(slices.Clone(layoutReaders), func(r units.Reader) bool { return r.Language != language })
}

// productsOf keeps the products built in the language, or all for "".
func productsOf(products []runtimes.Product, language string) []runtimes.Product {
	if language == "" {
		return products
	}
	return slices.DeleteFunc(slices.Clone(products), func(p runtimes.Product) bool { return p.Technology != language })
}

// SharedGroup is the container a component sits in when several
// containers' entries reach it, since a C4 component belongs to one
// container.
const SharedGroup = "Shared"

// Grouping is how a repo regroups units, read from the architecture key of
// .fitnessrc.json.
type Grouping struct {
	// ComponentFolders makes each child folder of an entry one component,
	// with the folders under it folded in.
	ComponentFolders []string
	// Groups draws every product or unit path a group's patterns match
	// as one container or component under the group's name.
	Groups map[string][]string
}

// Derived is the architecture a repo's code states with no view's claim:
// units, edges, containers and components, each at the line proving it.
type Derived struct {
	units.Layout
	Containers     []DerivedContainer `json:"containers"`
	Components     []DerivedComponent `json:"components"`
	ComponentEdges []units.Edge       `json:"componentEdges"`
}

// DerivedContainer is one shipped product, or a group of products, with the
// folders it is built from.
type DerivedContainer struct {
	Name       string         `json:"name"`
	Kind       string         `json:"kind"`
	Technology string         `json:"technology"`
	Paths      []string       `json:"paths"`
	At         units.Location `json:"at"`
}

// DerivedComponent is one or more units drawn as one component. Container
// is the one container whose entries reach it, SharedGroup when several
// do, and empty when none does; ReachedBy names them all.
type DerivedComponent struct {
	Name      string         `json:"name"`
	Units     []string       `json:"units"`
	Container string         `json:"container"`
	ReachedBy []string       `json:"reachedBy"`
	At        units.Location `json:"at"`
}

// groupKind is the kind of a container several products fold into.
const groupKind = "group"

// Derive reads the repo under root as its code states it, in every
// language, regrouped by g.
func Derive(root string, g Grouping) Derived {
	return derive(root, g, "")
}

// DeriveLanguage reads only the code of one language, as named by its
// Technology such as "Go" or "Swift". Group patterns that name another
// language's folders are not reported as unmatched.
func DeriveLanguage(root string, g Grouping, language string) Derived {
	return derive(root, g, language)
}

// derive reads every language, or only the one named.
func derive(root string, g Grouping, language string) Derived {
	files := walkfs.FilesByExt(root, "")
	m := Model{repo: newRepository(root, files)}
	m.inventory(root, files)
	d := Derived{Layout: units.Read(m.codeRepo(), readersOf(language))}
	report := runtimes.Find(root, m.repo.sorted(), m.product, derivedRuntimes)
	report.Products = productsOf(report.Products, language)
	d.Errors = append(d.Errors, report.Errors...)
	d.containers(report.Products, g)
	d.components(g)
	d.place(report.Products, g)
	d.componentEdges(g)
	if language == "" {
		d.unmatched(g, report.Products)
	}
	d.nonNil()
	return d
}

// containers draws one container per product, or one per group its paths
// match.
func (d *Derived) containers(products []runtimes.Product, g Grouping) {
	index := map[string]int{}
	for _, p := range products {
		name, kind := containerOf(p, g)
		i, ok := index[name]
		if !ok {
			index[name] = len(d.Containers)
			d.Containers = append(d.Containers, DerivedContainer{Name: name, Kind: kind, Technology: p.Technology, Paths: slices.Clone(p.Paths), At: units.Location(p.At)})
			continue
		}
		c := &d.Containers[i]
		c.Paths = appendNew(c.Paths, p.Paths...)
		if !slices.Contains(strings.Split(c.Technology, ", "), p.Technology) {
			c.Technology += ", " + p.Technology
		}
	}
}

// containerOf names the container a product ships as: its group, or the
// product itself.
func containerOf(p runtimes.Product, g Grouping) (name, kind string) {
	for _, dir := range p.Paths {
		if group := groupOf(dir, g); group != "" {
			return group, groupKind
		}
	}
	return p.Name, p.Kind
}

// componentOf names the component a unit folds into: its group, the child
// of a component folder holding it, or the unit itself.
func componentOf(unit string, g Grouping) string {
	if group := groupOf(unit, g); group != "" {
		return group
	}
	for _, folder := range g.ComponentFolders {
		if child := childOf(path.Clean(folder), unit); child != "" {
			return child
		}
	}
	return unit
}

// childOf is the child folder of folder holding unit, or "" when folder
// does not hold it; the root "." holds every top-level folder.
func childOf(folder, unit string) string {
	rest, ok := strings.CutPrefix(unit, folder+"/")
	if folder == "." {
		rest, ok = unit, unit != "."
	}
	if !ok {
		return ""
	}
	child, _, _ := strings.Cut(rest, "/")
	return path.Join(folder, child)
}

// groupOf is the first group, by name, one of whose patterns covers p.
func groupOf(p string, g Grouping) string {
	for _, name := range sortedKeys(g.Groups) {
		for _, pattern := range g.Groups[name] {
			if covers(path.Clean(pattern), p) {
				return name
			}
		}
	}
	return ""
}

// components folds the units into components, in unit path order, each
// proved by its first unit.
func (d *Derived) components(g Grouping) {
	index := map[string]int{}
	for _, u := range d.Units {
		name := componentOf(u.Path, g)
		if i, ok := index[name]; ok {
			d.Components[i].Units = append(d.Components[i].Units, u.Path)
			continue
		}
		index[name] = len(d.Components)
		d.Components = append(d.Components, DerivedComponent{Name: name, Units: []string{u.Path}, At: u.At})
	}
}

// place sits each component in the container whose entries' imports reach
// it, or the shared group when several do.
func (d *Derived) place(products []runtimes.Product, g Grouping) {
	reached := d.reached(products, g)
	for i := range d.Components {
		c := &d.Components[i]
		c.ReachedBy = reached[c.Name]
		slices.Sort(c.ReachedBy)
		c.Container = placed(c.ReachedBy)
	}
}

// placed is the one container of those reaching a component, the shared
// group for several, or "" for none.
func placed(reachedBy []string) string {
	switch len(reachedBy) {
	case 0:
		return ""
	case 1:
		return reachedBy[0]
	}
	return SharedGroup
}

// reached lists, by component, the containers whose entries reach it.
func (d *Derived) reached(products []runtimes.Product, g Grouping) map[string][]string {
	next := map[string][]string{}
	for _, e := range d.Edges {
		next[e.From] = append(next[e.From], e.To)
	}
	reached := map[string][]string{}
	for _, p := range products {
		name, _ := containerOf(p, g)
		for unit := range closure(d.entries(p.Paths), next) {
			component := componentOf(unit, g)
			reached[component] = appendNew(reached[component], name)
		}
	}
	return reached
}

// entries lists the unit each product folder is built from: the unit at
// that folder, or the one most closely holding it.
func (d *Derived) entries(folders []string) []string {
	var found []string
	for _, f := range folders {
		if unit := units.Owner(d.Units, f); unit != "" {
			found = append(found, unit)
		}
	}
	return found
}

// closure is every unit start holds or reaches through next.
func closure(start []string, next map[string][]string) map[string]bool {
	seen := map[string]bool{}
	queue := slices.Clone(start)
	for len(queue) > 0 {
		unit := queue[0]
		queue = queue[1:]
		if seen[unit] {
			continue
		}
		seen[unit] = true
		queue = append(queue, next[unit]...)
	}
	return seen
}

// componentEdges lifts each unit edge between two components to one edge,
// proved by the first unit edge between them.
func (d *Derived) componentEdges(g Grouping) {
	seen := map[[2]string]bool{}
	for _, e := range d.Edges {
		from, to := componentOf(e.From, g), componentOf(e.To, g)
		key := [2]string{from, to}
		if from == to || seen[key] {
			continue
		}
		seen[key] = true
		d.ComponentEdges = append(d.ComponentEdges, units.Edge{From: from, To: to, At: e.At})
	}
}

// unmatched reports each component folder and group pattern that covers
// no unit or product folder, since it then regroups nothing.
func (d *Derived) unmatched(g Grouping, products []runtimes.Product) {
	var folders []string
	for _, u := range d.Units {
		folders = append(folders, u.Path)
	}
	for _, p := range products {
		folders = append(folders, p.Paths...)
	}
	d.missing(folders, "componentFolders", g.ComponentFolders)
	for _, name := range sortedKeys(g.Groups) {
		d.missing(folders, "groups."+name, g.Groups[name])
	}
}

// missing reports each pattern of the key that covers none of folders.
func (d *Derived) missing(folders []string, key string, patterns []string) {
	for _, p := range patterns {
		if !slices.ContainsFunc(folders, func(f string) bool { return covers(path.Clean(p), f) || p == "." }) {
			d.Errors = append(d.Errors, configFile+": architecture."+key+" names "+p+", which matches no package or product folder")
		}
	}
}

// nonNil makes every list empty rather than null, so the JSON holds one
// shape.
func (d *Derived) nonNil() {
	d.Errors = orEmpty(d.Errors)
	d.Modules = orEmpty(d.Modules)
	d.Units = orEmpty(d.Units)
	d.Edges = orEmpty(d.Edges)
	d.Containers = orEmpty(d.Containers)
	d.Components = orEmpty(d.Components)
	d.ComponentEdges = orEmpty(d.ComponentEdges)
	for i := range d.Components {
		d.Components[i].ReachedBy = orEmpty(d.Components[i].ReachedBy)
	}
}

// orEmpty is list, or an empty list for nil.
func orEmpty[T any](list []T) []T {
	if list == nil {
		return []T{}
	}
	return list
}

// configFile is where a repo sets its Grouping.
const configFile = ".fitnessrc.json"

// appendNew appends each value list does not hold yet.
func appendNew(list []string, values ...string) []string {
	for _, v := range values {
		if !slices.Contains(list, v) {
			list = append(list, v)
		}
	}
	return list
}
