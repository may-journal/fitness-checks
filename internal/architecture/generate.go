package architecture

import (
	"fmt"
	"path"
	"slices"
	"strconv"
	"strings"
)

// GeneratedMarker is the first line of a view that ViewsFix writes. Only a
// view starting with it is judged against the model the code states.
const GeneratedMarker = "<!-- `fitness architecture-components --fix` writes this view from the code; edit only its people, external systems, their arrows and their rows. -->"

// ViewsFix is the command that writes the containers and components views.
const ViewsFix = "fitness architecture-components --fix"

// nodeStyles color each kind of node as the legends do.
var nodeStyles = map[string]string{"person": personStyle, "container": containerStyle, "component": componentStyle, "external": externalStyle}

const (
	personStyle    = `$bgColor="#334155", $borderColor="#1e293b", $fontColor="#ffffff"`
	containerStyle = `$bgColor="#0f766e", $borderColor="#115e59", $fontColor="#ffffff"`
	componentStyle = `$bgColor="#b45309", $borderColor="#92400e", $fontColor="#ffffff"`
	externalStyle  = `$bgColor="#64748b", $borderColor="#475569", $fontColor="#ffffff"`
)

// indent is one level of diagram nesting.
const indent = "    "

// viewWriter builds one generated view: its diagram statements, styles and
// callout rows, numbering nodes and lettering arrows in the order written.
type viewWriter struct {
	file           string
	k              kept
	nodes, arrows  []string
	styles         []string
	numbered       []string
	lettered       []string
	number, letter int
}

func newWriter(file, body string) *viewWriter {
	return &viewWriter{file: file, k: readKept(body)}
}

// node writes one numbered node with its style and callout row.
func (w *viewWriter) node(depth int, macro, id, label string, rest []string, style string, row [2]string) {
	w.number++
	args := append([]string{id, quote(strconv.Itoa(w.number) + " " + label)}, rest...)
	w.nodes = append(w.nodes, strings.Repeat(indent, depth)+macro+"("+strings.Join(args, ", ")+")")
	w.styles = append(w.styles, indent+"UpdateElementStyle("+id+", "+nodeStyles[style]+")")
	w.numbered = append(w.numbered, tableRow(strconv.Itoa(w.number), row))
}

// arrow writes one lettered arrow and its callout row.
func (w *viewWriter) arrow(macro, from, to, label string, row [2]string) {
	letter := calloutLetter(w.letter)
	w.letter++
	w.arrows = append(w.arrows, indent+macro+"("+from+", "+to+", "+quote(strings.TrimSpace(letter+" "+label))+")")
	w.lettered = append(w.lettered, tableRow(letter, row))
}

// line writes one unnumbered statement, such as a boundary's brace.
func (w *viewWriter) line(depth int, text string) {
	w.nodes = append(w.nodes, strings.Repeat(indent, depth)+text)
}

// keptNodes writes the kept persons, or the kept external systems, with
// the rows they had.
func (w *viewWriter) keptNodes(persons bool) {
	for _, n := range w.k.nodes {
		if person(n.macro) == persons {
			w.node(1, n.macro, n.id, n.name, n.rest, map[bool]string{true: "person", false: "external"}[persons], w.k.rows[n.callout])
		}
	}
}

// keptArrows writes each kept arrow with the row it had.
func (w *viewWriter) keptArrows() {
	for _, a := range w.k.arrows {
		w.arrow(a.macro, a.from, a.to, a.label, w.k.rows[a.callout])
	}
}

// proof is a Why cell linking the line that proves a row.
func (w *viewWriter) proof(at Location) string {
	rel := relativeTo(path.Dir(w.file), at.Path)
	return fmt.Sprintf("[%s](%s#L%d) proves it.", at.Path, rel, at.Line)
}

// doc joins the marker, heading, diagram, legend, note and callout table.
func (w *viewWriter) doc(heading, form, title, legend, note string) string {
	out := []string{GeneratedMarker, "", "# " + heading, "", "```mermaid", form, indent + "title " + title, ""}
	out = append(out, w.nodes...)
	out = append(out, "")
	out = appendBlock(out, w.arrows)
	out = append(out, w.styles...)
	out = append(out, "```", "", legend, "", "Numbers on nodes and letters on arrows match the callout table. "+note, "", "| # | Description | Why |", "| --- | --- | --- |")
	out = append(out, w.numbered...)
	out = append(out, w.lettered...)
	return strings.Join(out, "\n") + "\n"
}

// appendBlock appends lines and a blank line after them, or nothing.
func appendBlock(out, lines []string) []string {
	if len(lines) == 0 {
		return out
	}
	return append(append(out, lines...), "")
}

// titleOr is the kept title, or fallback for a view that had none.
func (w *viewWriter) titleOr(fallback string) string {
	if w.k.title != "" {
		return w.k.title
	}
	return fallback
}

func tableRow(callout string, cells [2]string) string {
	return "| " + callout + " | " + cells[0] + " | " + cells[1] + " |"
}

// calloutLetter is the nth arrow letter by the doubling: A to Z, then AA
// to ZZ, then AAA.
func calloutLetter(n int) string {
	return strings.Repeat(string(rune('A'+n%26)), n/26+1)
}

// relativeTo is the link from folder dir to the repo path target.
func relativeTo(dir, target string) string {
	up := ""
	for d := dir; d != "." && d != ""; d = path.Dir(d) {
		up += "../"
	}
	return up + target
}

// slug is a Mermaid ID made from a name.
func slug(name string) string {
	id := strings.Trim(strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			return r
		}
		return '_'
	}, strings.ToLower(name)), "_")
	if id == "" || id[0] <= '9' {
		id = "n_" + id
	}
	return id
}

// unique is base, or base with the first free number after it.
func unique(used map[string]bool, base string) string {
	id := base
	for n := 2; used[id]; n++ {
		id = base + "_" + strconv.Itoa(n)
	}
	used[id] = true
	return id
}

// describe names what a container or component is built from: its group's
// patterns, its folder when that holds every path, or its paths.
func describe(name string, paths []string, g Grouping) string {
	if patterns, ok := g.Groups[name]; ok {
		return strings.Join(patterns, ", ")
	}
	if !slices.ContainsFunc(paths, func(p string) bool { return !covers(name, p) }) {
		return name
	}
	return strings.Join(paths, ", ")
}
