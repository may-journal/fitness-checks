package layout

import (
	"path"
	"regexp"
	"sort"
	"strings"

	"github.com/may-journal/fitness-checks/internal/units"
	"github.com/may-journal/fitness-runner/go/pkg/runtimes"
)

// Manifest is the Swift package manifest.
const Manifest = "Package.swift"

// pkgManifest is what one Package.swift declares.
type pkgManifest struct {
	name    string
	at      units.Location
	targets []target
}

// target is one target a Package.swift declares, with its source folder.
type target struct {
	kind, name, folder string
	test               bool
	at                 units.Location
	deps               []dependency
}

// dependency is one target a target depends on by name.
type dependency struct {
	name string
	at   units.Location
}

var (
	packageName = regexp.MustCompile(`Package\s*(\()\s*name\s*:\s*"([^"]+)"`)
	targetCall  = regexp.MustCompile(`^\.(target|executableTarget|testTarget|macro|plugin|systemLibrary|binaryTarget)\s*\(`)
	byName      = regexp.MustCompile(`^\.(?:target|byName)\s*\(\s*name\s*:\s*"([^"]+)"`)
	labeled     = regexp.MustCompile(`^(\w+)\s*:\s*`)
	quoted      = regexp.MustCompile(`^"([^"]*)"$`)
)

// sourceRoots are the folders SwiftPM looks in for a target given no
// path; the kinds it lists nothing for build no Swift sources.
var sourceRoots = map[string]string{"target": "Sources", "executableTarget": "Sources", "macro": "Sources", "plugin": "Plugins", "testTarget": "Tests"}

// parsePackage reads a Package.swift's code view: the package name and
// each target with its folder and dependencies, or the error that stops it.
func parsePackage(file string, lines []string) (pkgManifest, string) {
	src := source{file: file, text: strings.Join(lines, "\n")}
	offset := 0
	for _, line := range lines {
		src.starts = append(src.starts, offset)
		offset += len(line) + 1
	}
	name := packageName.FindStringSubmatchIndex(src.text)
	if name == nil {
		return pkgManifest{}, units.Location{Path: file, Line: 1}.String() + ": Package.swift names no package"
	}
	p := pkgManifest{name: src.text[name[4]:name[5]], at: src.at(name[4])}
	args, _ := src.split(name[2])
	for _, arg := range args {
		if label, _, at := src.label(arg); label == "targets" {
			p.targets = src.targets(at)
		}
	}
	return p, ""
}

// targets reads the targets: list whose bracket opens at open. Kinds with
// no source root build no Swift and are left out.
func (s source) targets(open int) []target {
	var targets []target
	for _, item := range s.list(open) {
		if t, ok := s.targetItem(item); ok {
			targets = append(targets, t)
		}
	}
	return targets
}

// list is the items of the list whose bracket opens at open, or none when
// no list opens there.
func (s source) list(open int) [][2]int {
	if open >= len(s.text) || s.text[open] != '[' {
		return nil
	}
	items, _ := s.split(open)
	return items
}

// targetItem reads one targets: item as a target call. It reports whether
// the target is named and its kind has a source root.
func (s source) targetItem(item [2]int) (target, bool) {
	call := targetCall.FindStringSubmatchIndex(s.text[item[0]:item[1]])
	if call == nil {
		return target{}, false
	}
	kind := s.text[item[0]+call[2] : item[0]+call[3]]
	t := s.target(kind, item[0]+call[1]-1)
	return t, t.name != "" && sourceRoots[kind] != ""
}

// source is a manifest's text with the offset each line starts at.
type source struct {
	file   string
	text   string
	starts []int
}

// at is the location of an offset into the text.
func (s source) at(offset int) units.Location {
	return units.Location{Path: s.file, Line: sort.SearchInts(s.starts, offset+1)}
}

// target reads the call of kind whose parenthesis opens at open.
func (s source) target(kind string, open int) target {
	args, _ := s.split(open)
	t := target{kind: kind, test: kind == "testTarget"}
	folder := ""
	for _, a := range args {
		if f := s.targetArg(&t, a); f != "" {
			folder = f
		}
	}
	if folder == "" {
		folder = path.Join(sourceRoots[kind], t.name)
	}
	t.folder = runtimes.Beside(s.file, folder)
	return t
}

// targetArg reads one argument of a target call into t, and returns the
// folder a path: argument names.
func (s source) targetArg(t *target, a [2]int) string {
	label, value, at := s.label(a)
	switch label {
	case "name":
		t.name, t.at = unquote(value), s.at(at)
	case "path":
		return unquote(value)
	case "dependencies":
		t.deps = s.dependencies(at)
	}
	return ""
}

// dependencies reads target names given as strings, .target(name:) or
// .byName(name:). Other packages' products are left out, as no unit here
// builds them.
func (s source) dependencies(open int) []dependency {
	var deps []dependency
	for _, item := range s.list(open) {
		if name := s.depName(item); name != "" {
			deps = append(deps, dependency{name: name, at: s.at(item[0])})
		}
	}
	return deps
}

// depName is the target one dependencies: item names.
func (s source) depName(item [2]int) string {
	text := s.text[item[0]:item[1]]
	if m := byName.FindStringSubmatch(text); m != nil {
		return m[1]
	}
	return unquote(text)
}

// label splits one argument into its label, its value and the value's
// offset.
func (s source) label(arg [2]int) (string, string, int) {
	text := s.text[arg[0]:arg[1]]
	m := labeled.FindStringSubmatch(text)
	if m == nil {
		return "", text, arg[0]
	}
	return m[1], text[len(m[0]):], arg[0] + len(m[0])
}

// split lists the trimmed comma-separated items in the bracket opening at
// open, skipping nested brackets and strings. It returns the offset after
// the closing bracket.
func (s source) split(open int) ([][2]int, int) {
	sp := splitter{s: s, start: open + 1}
	for i := open; i < len(s.text); i++ {
		var done bool
		if i, done = sp.step(i); done {
			return sp.items, i + 1
		}
	}
	return sp.items, len(s.text)
}

// splitter walks a bracket's text, keeping its depth and the items seen.
type splitter struct {
	s     source
	items [][2]int
	depth int
	start int
}

// step reads the byte at i and returns the offset to go on from, and
// whether it closed the outer bracket.
func (sp *splitter) step(i int) (int, bool) {
	switch c := sp.s.text[i]; {
	case c == '"':
		return sp.s.stringEnd(i), false
	case strings.IndexByte("([{", c) >= 0:
		sp.depth++
	case strings.IndexByte(")]}", c) >= 0:
		return sp.close(i)
	default:
		sp.comma(c, i)
	}
	return i, false
}

// comma ends an item at a comma directly inside the outer bracket.
func (sp *splitter) comma(c byte, i int) {
	if c == ',' && sp.depth == 1 {
		sp.items, sp.start = sp.s.add(sp.items, sp.start, i), i+1
	}
}

// close leaves one bracket at i and adds the last item when it was the
// outer one.
func (sp *splitter) close(i int) (int, bool) {
	if sp.depth--; sp.depth > 0 {
		return i, false
	}
	sp.items = sp.s.add(sp.items, sp.start, i)
	return i, true
}

// add appends the trimmed span from start to end, unless it is empty.
func (s source) add(items [][2]int, start, end int) [][2]int {
	text := s.text[start:end]
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return items
	}
	from := start + strings.Index(text, trimmed)
	return append(items, [2]int{from, from + len(trimmed)})
}

// stringEnd is the offset of the quote closing the string opening at i.
func (s source) stringEnd(i int) int {
	for j := i + 1; j < len(s.text); j++ {
		switch s.text[j] {
		case '\\':
			j++
		case '"':
			return j
		}
	}
	return len(s.text)
}

// unquote is a string literal's text, or "" for any other value.
func unquote(value string) string {
	if m := quoted.FindStringSubmatch(strings.TrimSpace(value)); m != nil {
		return m[1]
	}
	return ""
}
