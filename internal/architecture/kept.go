package architecture

import (
	"strings"

	"github.com/may-journal/fitness-runner/go/pkg/mermaid"
)

// kept is what a generated view carries over from the view it rewrites,
// since no code states it. That is the title, the system boundary, each
// person and external system, the arrows touching them, and their rows.
type kept struct {
	title    string
	boundary []string
	nodes    []keptNode
	arrows   []keptArrow
	rows     map[string][2]string
	// ids are the IDs the view gave its containers and components, by
	// idKey, so a rewrite keeps the IDs kept arrows name.
	ids map[string]string
}

// keptNode is a person or external system: its macro, ID, label without
// its number, the arguments after the label, and its old callout.
type keptNode struct {
	macro, id, name, callout string
	rest                     []string
}

// keptArrow is an arrow touching a kept node, with the label words after
// its old callout letter.
type keptArrow struct {
	macro, from, to, callout, label string
}

// readKept reads the first numbered diagram of a view body and the callout
// table after it. An empty body keeps nothing.
func readKept(body string) kept {
	k := kept{rows: map[string][2]string{}, ids: map[string]string{}}
	blocks := mermaid.ParseDoc(body)
	for i, block := range blocks {
		if d, ok := block.(*mermaid.DiagramBlock); ok && d.HasCallouts() {
			k.diagram(d.Body)
			k.table(blocks[i+1:])
			break
		}
	}
	k.arrows = k.touching()
	return k
}

// diagram reads the title, boundary, kept nodes and every arrow.
func (k *kept) diagram(body string) {
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if title, ok := strings.CutPrefix(line, "title "); ok {
			k.title = strings.TrimSpace(title)
		}
		if call := mermaid.C4Macro.FindStringSubmatch(line); call != nil {
			k.macro(call[1], mermaid.SplitArgs(call[2]))
		}
	}
}

// macro files one C4 call as an arrow, a kept node, the boundary, or a
// container or component ID.
func (k *kept) macro(name string, args []string) {
	switch {
	case len(args) < 2:
	case contains(c4Relations, name):
		callout, label := splitCallout(unquote(args[2:]))
		k.arrows = append(k.arrows, keptArrow{macro: name, from: args[0], to: args[1], callout: callout, label: label})
	default:
		k.element(name, args)
	}
}

// element keeps a person or external system, the first system boundary,
// and the ID of each container or component.
func (k *kept) element(name string, args []string) {
	switch {
	case person(name) || external(name):
		callout, label := splitCallout(strings.Trim(args[1], `"`))
		k.nodes = append(k.nodes, keptNode{macro: name, id: args[0], name: label, callout: callout, rest: args[2:]})
	case name == "System_Boundary" && k.boundary == nil:
		_, label := splitCallout(strings.Trim(args[1], `"`))
		k.boundary = []string{args[0], quote(label)}
	default:
		k.named(name, args)
	}
}

// named records the ID of a container or component by its label.
func (k *kept) named(macro string, args []string) {
	_, label := splitCallout(strings.Trim(args[1], `"`))
	if key := idKey(macro, label); key != "" && k.ids[key] == "" {
		k.ids[key] = args[0]
	}
}

// idKey files a container, container boundary or component under its
// kind and label, or is "" for any other macro.
func idKey(macro, label string) string {
	switch {
	case strings.HasPrefix(macro, "Component"):
		return "component " + label
	case strings.HasPrefix(macro, "Container"):
		return "container " + label
	}
	return ""
}

// unquote is the first argument without its quotes, or "".
func unquote(args []string) string {
	if len(args) == 0 {
		return ""
	}
	return strings.Trim(args[0], `"`)
}

// splitCallout splits a label into its leading number or letters and the
// words after them.
func splitCallout(label string) (callout, rest string) {
	first, rest, _ := strings.Cut(label, " ")
	if mermaid.IsLetterCallout(first) || isNumber(first) {
		return first, rest
	}
	return "", label
}

func isNumber(word string) bool {
	return word != "" && strings.Trim(word, "0123456789") == ""
}

// table reads the callout rows of the first table among blocks.
func (k *kept) table(blocks []mermaid.DocBlock) {
	for _, block := range blocks {
		if t, ok := block.(*mermaid.CalloutTableBlock); ok {
			k.cells(t.Rows)
			return
		}
	}
}

// cells keeps each row's description and why by its callout.
func (k *kept) cells(rows [][]string) {
	for _, row := range rows {
		if len(row) >= 3 {
			k.rows[row[0]] = [2]string{row[1], row[2]}
		}
	}
}

// touching keeps the arrows with a kept node at either end.
func (k *kept) touching() []keptArrow {
	ids := map[string]bool{}
	for _, n := range k.nodes {
		ids[n.id] = true
	}
	var out []keptArrow
	for _, a := range k.arrows {
		if ids[a.from] || ids[a.to] {
			out = append(out, a)
		}
	}
	return out
}
