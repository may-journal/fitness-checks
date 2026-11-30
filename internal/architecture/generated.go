package architecture

import (
	"cmp"
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/may-journal/fitness-checks/internal/config"
)

// generatedFiles are the views ViewsFix writes, by view, with the file each
// takes when the repo has none yet.
var generatedFiles = map[string]string{"containers": "02-containers.md", "components": "03-components.md"}

// ReadGrouping reads the architecture key of root's .fitnessrc.json.
func ReadGrouping(root string) (Grouping, error) {
	var c struct {
		Architecture struct {
			ComponentFolders []string            `json:"componentFolders"`
			Groups           map[string][]string `json:"groups"`
		} `json:"architecture"`
	}
	err := config.Read(root, &c)
	return Grouping{ComponentFolders: c.Architecture.ComponentFolders, Groups: c.Architecture.Groups}, err
}

// RewriteViews writes the containers and components views under root from
// the model its code states. Each keeps what only the view states, and a
// view already holding what it would write is left alone.
func RewriteViews(root string) error {
	g, err := ReadGrouping(root)
	if err != nil {
		return err
	}
	d := Derive(root, g)
	for _, view := range sortedKeys(generatedFiles) {
		if err := rewriteGenerated(root, viewPath(root, view), view, d, g); err != nil {
			return err
		}
	}
	return nil
}

func rewriteGenerated(root, file, view string, d Derived, g Grouping) error {
	full := filepath.Join(root, filepath.FromSlash(file))
	body, err := readOptional(full)
	if err != nil {
		return err
	}
	next := writeView(file, view, body, d, g)
	if next == body {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return err
	}
	return os.WriteFile(full, []byte(next), 0o644)
}

// readOptional is a file's text, or "" when it does not exist.
func readOptional(full string) (string, error) {
	body, err := os.ReadFile(full)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	return string(body), err
}

// viewPath is the repo path of a view: the one the repo has, or a new one
// beside its other views under docs/architecture.
func viewPath(root, view string) string {
	dir := "docs/architecture"
	for _, d := range []string{"docs/architecture", "architecture"} {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(d))); err == nil {
			dir = d
			break
		}
	}
	return path.Join(dir, generatedFiles[view])
}

// writeView is what ViewsFix writes for view, over its current body.
func writeView(file, view, body string, d Derived, g Grouping) string {
	w := newWriter(file, body)
	ids := newIDs(d, w.k.ids)
	if view == "containers" {
		return writeContainersView(w, d, g, ids)
	}
	return writeComponentsView(w, d, g, ids)
}

// Generated reports whether body is a view ViewsFix wrote.
func Generated(body string) bool {
	first, _, _ := strings.Cut(body, "\n")
	return strings.TrimSpace(first) == GeneratedMarker
}

// generatedErrors fails the generated view of the given kind when it differs
// from what ViewsFix writes. It reports whether the view is generated.
func (m *Model) generatedErrors(view string) ([]string, bool) {
	file, body := m.generatedView(view)
	if file == "" {
		return nil, false
	}
	g, err := ReadGrouping(m.repo.root)
	if err != nil {
		return []string{file + ":1: " + err.Error()}, true
	}
	if writeView(file, view, body, Derive(m.repo.root, g), g) != body {
		return []string{file + ":1: the generated " + view + " view differs from what the code states; run `" + ViewsFix + "` to rewrite it"}, true
	}
	return nil, true
}

// generatedView is the path and text of the view of the given kind when
// ViewsFix wrote it, or empty strings.
func (m *Model) generatedView(view string) (file, body string) {
	file = m.viewFileOf(view)
	body, err := readOptional(filepath.Join(m.repo.root, filepath.FromSlash(file)))
	if file == "" || err != nil || !Generated(body) {
		return "", ""
	}
	return file, body
}

// viewFileOf is the first view file of the given kind the model read.
func (m *Model) viewFileOf(view string) string {
	for _, file := range m.Files {
		if viewFile(file) == view {
			return file
		}
	}
	return ""
}

// viewIDs are the Mermaid IDs generated views give each container, the
// shared group and each component, the same in both views.
type viewIDs struct {
	containers, components map[string]string
	shared, unreached      string
}

// unreachedGroup holds the components no container's entries reach, since
// a C4 component sits inside a boundary.
const unreachedGroup = "Unreached"

// newIDs names containers first, then the shared group, then components,
// so one ID never names two. Each keeps the ID the view gave its name, when
// that is still free, so the arrows a view keeps still meet it.
func newIDs(d Derived, old map[string]string) viewIDs {
	used := map[string]bool{}
	ids := viewIDs{containers: map[string]string{}, components: map[string]string{}}
	for _, c := range d.Containers {
		ids.containers[c.Name] = pickID(used, old["container "+c.Name], c.Name)
	}
	ids.shared = pickID(used, old["container "+SharedGroup], SharedGroup)
	ids.unreached = pickID(used, old["container "+unreachedGroup], unreachedGroup)
	for _, c := range d.Components {
		ids.components[c.Name] = pickID(used, old["component "+c.Name], c.Name)
	}
	return ids
}

// pickID is the old ID when it is free, or a free one made from name.
func pickID(used map[string]bool, old, name string) string {
	if old != "" && !used[old] {
		used[old] = true
		return old
	}
	return unique(used, slug(name))
}

// writeContainersView writes each container inside the kept system
// boundary, between the kept persons and external systems. An arrow joins
// two containers whose components import each other.
func writeContainersView(w *viewWriter, d Derived, g Grouping, ids viewIDs) string {
	title := w.titleOr("Containers")
	w.keptNodes(true)
	boundary := w.k.boundary
	if boundary == nil {
		boundary = []string{"system", quote(title)}
	}
	w.line(1, "System_Boundary("+strings.Join(boundary, ", ")+") {")
	for _, c := range d.Containers {
		w.node(2, "Container", ids.containers[c.Name], c.Name, []string{quote(c.Technology), quote(describe(c.Name, c.Paths, g))}, "container", [2]string{"Ships what `" + describe(c.Name, c.Paths, g) + "` builds.", w.proof(Location(c.At))})
	}
	w.line(1, "}")
	w.keptNodes(false)
	w.keptArrows()
	for _, e := range containerEdges(d) {
		w.arrow("Rel", ids.containers[e.From], ids.containers[e.To], "", [2]string{"`" + e.From + "` reaches `" + e.To + "`.", w.proof(Location(e.At))})
	}
	return w.doc("Containers", "C4Container", title, containersLegend, "Fitness writes each container and each arrow between two from the code.")
}

// containerEdges lifts each component edge between two containers'
// components to one edge between those containers.
func containerEdges(d Derived) []Edge {
	placed := map[string]string{}
	for _, c := range d.Components {
		placed[c.Name] = c.Container
	}
	var out []Edge
	seen := map[[2]string]bool{}
	for _, e := range d.ComponentEdges {
		key := [2]string{placed[e.From], placed[e.To]}
		if crossing(key) && !seen[key] {
			seen[key] = true
			out = append(out, Edge{From: key[0], To: key[1], At: Location(e.At)})
		}
	}
	return out
}

// Edge is a generated arrow between two named elements.
type Edge struct {
	From, To string
	At       Location
}

// crossing reports an edge between two different containers, neither the
// shared group nor none.
func crossing(ends [2]string) bool {
	own := func(name string) bool { return name != "" && name != SharedGroup }
	return own(ends[0]) && own(ends[1]) && ends[0] != ends[1]
}

// writeComponentsView writes each container's components inside its
// boundary, then the shared and the unreached groups. One arrow follows
// per component edge.
func writeComponentsView(w *viewWriter, d Derived, g Grouping, ids viewIDs) string {
	w.keptNodes(true)
	for _, c := range d.Containers {
		w.boundary("Container_Boundary", ids.containers[c.Name], c.Name, d, g, ids)
	}
	w.boundary("Container_Boundary", ids.shared, SharedGroup, d, g, ids)
	w.boundary("Container_Boundary", ids.unreached, "", d, g, ids)
	w.keptNodes(false)
	w.keptArrows()
	for _, e := range d.ComponentEdges {
		w.arrow("Rel", ids.components[e.From], ids.components[e.To], "", [2]string{"`" + e.From + "` imports `" + e.To + "`.", w.proof(Location(e.At))})
	}
	return w.doc("Components", "C4Component", w.titleOr("Components"), componentsLegend, "Fitness writes each component and each arrow between two from the code.")
}

// boundary writes a boundary holding the components placed in container,
// or nothing when none is.
func (w *viewWriter) boundary(macro, id, container string, d Derived, g Grouping, ids viewIDs) {
	if !placedIn(d, container) {
		return
	}
	w.line(1, macro+"("+id+", "+quote(cmp.Or(container, unreachedGroup))+") {")
	w.components(2, container, d, g, ids)
	w.line(1, "}")
}

func placedIn(d Derived, container string) bool {
	for _, c := range d.Components {
		if c.Container == container {
			return true
		}
	}
	return false
}

// components writes each component placed in container.
func (w *viewWriter) components(depth int, container string, d Derived, g Grouping, ids viewIDs) {
	for _, c := range d.Components {
		if c.Container == container {
			built := describe(c.Name, c.Units, g)
			w.node(depth, "Component", ids.components[c.Name], c.Name, []string{quote(technologyOf(d, c.Units)), quote(built)}, "component", [2]string{"Holds the code in `" + built + "`.", w.proof(Location(c.At))})
		}
	}
}

// technologyOf joins the distinct languages of the units at paths.
func technologyOf(d Derived, paths []string) string {
	var languages []string
	for _, u := range d.Units {
		if contains(paths, u.Path) && !contains(languages, u.Language) {
			languages = append(languages, u.Language)
		}
	}
	return strings.Join(languages, ", ")
}

const containersLegend = "```mermaid\nC4Container\n    title Legend\n\n" +
	"    Person(p, \"Person\", \"Human or agent actor\")\n" +
	"    System_Boundary(b, \"System boundary\") {\n" +
	"        Container(c, \"Container\", \"Tech\", \"Runnable or deployable unit\")\n" +
	"    }\n" +
	"    System_Ext(e, \"External\", \"Outside our boundary\")\n\n" +
	"    UpdateElementStyle(p, " + personStyle + ")\n" +
	"    UpdateElementStyle(c, " + containerStyle + ")\n" +
	"    UpdateElementStyle(e, " + externalStyle + ")\n```"

const componentsLegend = "```mermaid\nC4Component\n    title Legend\n\n" +
	"    Person(p, \"Person\", \"Human or agent actor\")\n" +
	"    Container_Boundary(cb, \"Container boundary\") {\n" +
	"        Component(c, \"Component\", \"Tech\", \"Logical unit\")\n" +
	"    }\n" +
	"    System_Ext(e, \"External\", \"Outside our boundary\")\n\n" +
	"    UpdateElementStyle(p, " + personStyle + ")\n" +
	"    UpdateElementStyle(c, " + componentStyle + ")\n" +
	"    UpdateElementStyle(e, " + externalStyle + ")\n```"
