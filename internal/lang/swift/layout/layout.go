// Package layout reads a Swift repo's layout from its own files. Each
// Package.swift product target, XcodeGen target and Xcode target is a unit.
// Edges come from target dependencies and the Swift references the views
// reader reads, and test targets stay out.
package layout

import (
	"path"
	"slices"
	"strings"

	"github.com/may-journal/fitness-checks/internal/units"
	"github.com/may-journal/fitness-runner/go/pkg/codemodel"
	"github.com/may-journal/fitness-runner/go/pkg/lang/swift"
	"github.com/may-journal/fitness-runner/go/pkg/lang/swift/views"
	"github.com/may-journal/fitness-runner/go/pkg/runtimes"
)

// Reader reads Swift packages, XcodeGen and Xcode projects.
var Reader = units.Reader{Language: swift.Technology, Read: read}

// Runtime reads each Package.swift executableTarget as a product, so it
// joins the containers runtimes.Find returns.
var Runtime = runtimes.Reader{Manifests: map[string]func(*runtimes.Finder, string){Manifest: executables}}

// executableKind is the kind of container an executableTarget ships as.
const executableKind = "executable target"

func read(repo codemodel.Repo) units.Layout {
	r := reader{repo: repo, seen: map[string]bool{}}
	for _, file := range slices.DeleteFunc(slices.Clone(repo.Files), ignored) {
		r.file(file)
	}
	r.references()
	return r.Layout
}

// file reads one project file by its name.
func (r *reader) file(file string) {
	switch path.Base(file) {
	case Manifest:
		if slices.Contains(r.repo.Product, file) {
			r.pkg(file)
		}
	case xcodeGenProject:
		r.xcodegen(file)
	case pbxproj:
		r.pbxproj(file)
	}
}

// references adds an edge for each Swift reference between units.
func (r *reader) references() {
	refs, errs := views.Reader.References(r.repo)
	r.Errors = append(r.Errors, errs...)
	for _, e := range units.Edges(r.Units, refs) {
		r.edge(e)
	}
}

// ignoredFolders hold fixtures and checkouts of other code, which build
// nothing of the repo's own.
var ignoredFolders = []string{"testdata", "vendor", "Fixtures", "Pods", "Carthage", ".build"}

// ignored reports a file under one of the ignored folders. A Package.swift
// is read only as product code, so one among tests is skipped too.
func ignored(file string) bool {
	return slices.ContainsFunc(strings.Split(path.Dir(file), "/"), func(s string) bool { return slices.Contains(ignoredFolders, s) })
}

type reader struct {
	units.Layout
	repo codemodel.Repo
	seen map[string]bool
}

// claim makes folder a unit of the target name, and reports whether it
// is one. A folder another target claimed first stays that target's, and
// a folder holding no product Swift file builds nothing, which is listed.
func (r *reader) claim(name, folder, module string, at units.Location) bool {
	if r.seen[folder] {
		return true
	}
	if !r.holdsSwift(folder) {
		r.Errors = append(r.Errors, at.String()+": target "+name+" builds from "+folder+", which holds no product Swift file")
		return false
	}
	r.seen[folder] = true
	r.Units = append(r.Units, units.Unit{Language: swift.Technology, Name: name, Path: folder, Module: module, At: at})
	return true
}

func (r *reader) holdsSwift(folder string) bool {
	return slices.ContainsFunc(codemodel.FilesWith(r.repo.Product, swift.Ext), func(f string) bool { return units.Holds(folder, f) })
}

// edge adds e unless an edge between the same units is already proved.
func (r *reader) edge(e units.Edge) {
	if !slices.ContainsFunc(r.Edges, func(o units.Edge) bool { return o.From == e.From && o.To == e.To }) {
		r.Edges = append(r.Edges, e)
	}
}

// pkg records a Package.swift as a module and its product targets as
// units. Each dependency on a sibling target is an edge at its line.
func (r *reader) pkg(file string) {
	lines := r.repo.Read(file)
	if lines == nil {
		r.Errors = append(r.Errors, units.Location{Path: file, Line: 1}.String()+": cannot read")
		return
	}
	p, err := parsePackage(file, lines)
	if err != "" {
		r.Errors = append(r.Errors, err)
		return
	}
	dir := path.Dir(file)
	r.Modules = append(r.Modules, units.Module{Name: p.name, Path: dir, At: p.at})
	folders := r.claimTargets(p.targets, dir)
	for _, t := range p.targets {
		r.dependencyEdges(t, folders)
	}
}

// claimTargets claims each non-test target's folder and maps each claimed
// target's name to its folder.
func (r *reader) claimTargets(targets []target, dir string) map[string]string {
	folders := map[string]string{}
	for _, t := range targets {
		if !t.test && r.claim(t.name, t.folder, dir, t.at) {
			folders[t.name] = t.folder
		}
	}
	return folders
}

// dependencyEdges adds an edge for each of t's dependencies on a claimed
// sibling target.
func (r *reader) dependencyEdges(t target, folders map[string]string) {
	from := folders[t.name]
	if from == "" {
		return
	}
	for _, d := range t.deps {
		if to, ok := folders[d.name]; ok {
			r.edge(units.Edge{From: from, To: to, At: d.at})
		}
	}
}

// finderPackage parses a Package.swift the finder reads. A parse error is
// left to the layout reader, which lists it.
func finderPackage(f *runtimes.Finder, file string) (pkgManifest, bool) {
	lines, ok := f.Lines(file)
	if !ok {
		return pkgManifest{}, false
	}
	p, err := parsePackage(file, lines)
	return p, err == ""
}

// executables adds each executableTarget of a Package.swift as a product
// built from its folder.
func executables(f *runtimes.Finder, file string) {
	p, ok := finderPackage(f, file)
	if !ok {
		return
	}
	for _, t := range p.targets {
		if t.kind == "executableTarget" && f.Exists(t.folder) {
			f.Products = append(f.Products, runtimes.Product{Kind: executableKind, Name: t.name, Technology: swift.Technology, Paths: []string{t.folder}, At: runtimes.Location(t.at)})
		}
	}
}
