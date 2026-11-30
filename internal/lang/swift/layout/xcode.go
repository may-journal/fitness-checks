package layout

import (
	"cmp"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/may-journal/fitness-checks/internal/units"
	"github.com/may-journal/fitness-runner/go/pkg/lang/swift"
	"github.com/may-journal/fitness-runner/go/pkg/runtimes"
	"go.yaml.in/yaml/v3"
)

const (
	// xcodeGenProject is the XcodeGen manifest that generates an Xcode
	// project.
	xcodeGenProject = "project.yml"
	// pbxproj is the project file inside an .xcodeproj folder.
	pbxproj = "project.pbxproj"
	// targetName is what an XcodeGen template source says for the name of
	// the target using it.
	targetName = "${target_name}"
)

var (
	nativeTarget = regexp.MustCompile(`isa\s*=\s*PBXNativeTarget\s*;`)
	nativeName   = regexp.MustCompile(`^\s*name\s*=\s*"?([^";]+)"?\s*;`)
	nativeType   = regexp.MustCompile(`^\s*productType\s*=\s*"?([^";]+)"?\s*;`)
	projectRoot  = regexp.MustCompile(`isa\s*=\s*PBXProject\s*;`)
)

// testType reports an XcodeGen or Xcode target type that builds tests.
func testType(t string) bool {
	return strings.Contains(t, "test")
}

// xcodegen records a project.yml as a module. Each source folder of its
// targets and their templates is a unit.
func (r *reader) xcodegen(file string) {
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(strings.Join(r.repo.Read(file), "\n")), &doc); err != nil {
		r.Errors = append(r.Errors, file+": "+err.Error())
		return
	}
	if len(doc.Content) == 0 {
		return
	}
	root, dir := doc.Content[0], path.Dir(file)
	name := field(root, "name")
	r.Modules = append(r.Modules, units.Module{Name: scalar(name, path.Base(dir)), Path: dir, At: units.Location{Path: file, Line: line(name, root)}})
	templates := field(root, "targetTemplates")
	each(field(root, "targets"), func(key, t *yaml.Node) {
		kind, sources := scalar(field(t, "type"), ""), sourcesOf(t)
		for _, tmpl := range listOf(field(t, "templates")) {
			used := field(templates, tmpl.Value)
			kind = cmp.Or(kind, scalar(field(used, "type"), ""))
			for _, s := range sourcesOf(used) {
				sources = append(sources, strings.ReplaceAll(s, targetName, key.Value))
			}
		}
		if testType(kind) {
			return
		}
		r.claimSources(key, sources, file, dir)
	})
}

// claimSources claims each source folder of target key that is code, not a
// resource.
func (r *reader) claimSources(key *yaml.Node, sources []string, file, dir string) {
	for _, s := range sources {
		if folder := runtimes.Beside(file, s); !r.resource(folder) {
			r.claim(key.Value, folder, dir, units.Location{Path: file, Line: key.Line})
		}
	}
}

// field is the value under key in a mapping, or nil.
func field(m *yaml.Node, key string) *yaml.Node {
	var found *yaml.Node
	each(m, func(k, v *yaml.Node) {
		if found == nil && k.Value == key {
			found = v
		}
	})
	return found
}

// each calls fn with every key and value of a mapping.
func each(m *yaml.Node, fn func(key, value *yaml.Node)) {
	if m == nil || m.Kind != yaml.MappingNode {
		return
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		fn(m.Content[i], m.Content[i+1])
	}
}

// listOf is a sequence's items, or a lone scalar as one item.
func listOf(n *yaml.Node) []*yaml.Node {
	switch {
	case n == nil:
		return nil
	case n.Kind == yaml.SequenceNode:
		return n.Content
	}
	return []*yaml.Node{n}
}

// cspell:ignore xcassets xcstrings stringsdict xcprivacy lproj xcdatamodeld xcmappingmodel xcconfig

// resourceExts are the folder and file extensions XcodeGen lists in sources
// for what it bundles rather than compiles.
var resourceExts = []string{".xcassets", ".icon", ".bundle", ".xcstrings", ".strings", ".stringsdict", ".xcprivacy", ".lproj", ".plist", ".entitlements", ".storyboard", ".xib", ".json", ".xcdatamodeld", ".xcmappingmodel", ".xcconfig", ".md"}

// resource reports a sources path that builds no Swift. It is a file other
// than Swift, or a bundle or resource folder holding no Swift.
func (r *reader) resource(p string) bool {
	if slices.Contains(r.repo.Files, p) {
		return path.Ext(p) != swift.Ext
	}
	return slices.Contains(resourceExts, strings.ToLower(path.Ext(p))) && !r.holdsSwift(p)
}

// compiled reports a sources entry that XcodeGen compiles, not one it marks
// a file or puts in another build phase.
func compiled(s *yaml.Node) bool {
	phase := scalar(field(s, "buildPhase"), "sources")
	return phase == "sources" && !slices.Contains([]string{"file", "folder"}, scalar(field(s, "type"), ""))
}

// sourcesOf lists a target's sources, each a path or a mapping with one.
func sourcesOf(t *yaml.Node) []string {
	var paths []string
	for _, s := range listOf(field(t, "sources")) {
		if !compiled(s) {
			continue
		}
		if p := scalar(s, scalar(field(s, "path"), "")); p != "" {
			paths = append(paths, p)
		}
	}
	return paths
}

// scalar is a scalar node's text, or otherwise when n is no scalar.
func scalar(n *yaml.Node, otherwise string) string {
	if n == nil || n.Kind != yaml.ScalarNode {
		return otherwise
	}
	return n.Value
}

// line is n's line, or fallback's when n is nil.
func line(n, fallback *yaml.Node) int {
	if n == nil {
		return fallback.Line
	}
	return n.Line
}

// pbxproj records an Xcode project as a module, with each non-test target a
// unit at the folder named as it.
func (r *reader) pbxproj(file string) {
	project := path.Dir(file)
	dir := path.Dir(project)
	if slices.Contains(r.repo.Files, path.Join(dir, xcodeGenProject)) {
		return
	}
	var t *target
	for i, text := range r.repo.Read(file) {
		t = r.pbxLine(t, project, text, units.Location{Path: file, Line: i + 1})
	}
}

// pbxLine reads one Xcode project line inside native target t. It returns
// the target the next line sits in.
func (r *reader) pbxLine(t *target, project, text string, at units.Location) *target {
	dir := path.Dir(project)
	switch {
	case projectRoot.MatchString(text):
		r.Modules = append(r.Modules, units.Module{Name: strings.TrimSuffix(path.Base(project), ".xcodeproj"), Path: dir, At: at})
	case nativeTarget.MatchString(text):
		return &target{at: at}
	case t == nil:
	case strings.TrimSpace(text) == "};":
		r.closeTarget(t, dir)
		return nil
	default:
		nativeField(t, text, at)
	}
	return t
}

// closeTarget claims a finished native target's folder unless it builds
// tests.
func (r *reader) closeTarget(t *target, dir string) {
	if t.name != "" && !t.test {
		r.claim(t.name, path.Join(dir, t.name), dir, t.at)
	}
}

// nativeField reads a native target's name, at its line, and whether its
// type builds tests.
func nativeField(t *target, text string, at units.Location) {
	if m := nativeName.FindStringSubmatch(text); m != nil {
		t.name, t.at = m[1], at
	}
	if m := nativeType.FindStringSubmatch(text); m != nil {
		t.test = testType(m[1])
	}
}
