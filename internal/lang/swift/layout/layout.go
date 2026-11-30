// Package layout reads a Swift repo's layout from its own files. Each
// Package.swift is a module whose product targets are units, at their own
// folder or Sources/<target>. Each XcodeGen or Xcode target's source
// folder is one unit too. Edges come from target dependencies and from
// the references the fitness-runner Swift views reader reads. Test
// targets stay out.
package layout

import (
	"path"
	"slices"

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
	for _, file := range repo.Files {
		switch path.Base(file) {
		case Manifest:
			r.pkg(file)
		case xcodeGenProject:
			r.xcodegen(file)
		case pbxproj:
			r.pbxproj(file)
		}
	}
	refs, errs := views.Reader.References(repo)
	r.Errors = append(r.Errors, errs...)
	for _, e := range units.Edges(r.Units, refs) {
		r.edge(e)
	}
	return r.Layout
}

type reader struct {
	units.Layout
	repo codemodel.Repo
	seen map[string]bool
}

// unit records folder as one unit, unless a unit already sits there or
// the folder holds no product Swift file, since then it builds nothing.
func (r *reader) unit(name, folder, module string, at units.Location) bool {
	if r.seen[folder] || !r.holdsSwift(folder) {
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

// pkg records a Package.swift as a module, each product target as a unit,
// and each dependency on a sibling target as an edge at its line.
func (r *reader) pkg(file string) {
	p, err := parsePackage(file, r.repo.Read(file))
	if err != "" {
		r.Errors = append(r.Errors, err)
		return
	}
	dir := path.Dir(file)
	r.Modules = append(r.Modules, units.Module{Name: p.name, Path: dir, At: p.at})
	folders := map[string]string{}
	for _, t := range p.targets {
		if t.test {
			continue
		}
		if r.unit(t.name, t.folder, dir, t.at) {
			folders[t.name] = t.folder
		} else if !r.seen[t.folder] {
			r.Errors = append(r.Errors, t.at.String()+": target "+t.name+" builds from "+t.folder+", which holds no product Swift file")
		}
	}
	for _, t := range p.targets {
		for _, d := range t.deps {
			if to, ok := folders[d.name]; ok && folders[t.name] != "" {
				r.edge(units.Edge{From: folders[t.name], To: to, At: d.at})
			}
		}
	}
}

// executables adds each executableTarget of a Package.swift as a product
// built from its folder.
func executables(f *runtimes.Finder, file string) {
	lines, ok := f.Lines(file)
	if !ok {
		return
	}
	p, err := parsePackage(file, lines)
	if err != "" {
		return // the layout reader lists the error
	}
	for _, t := range p.targets {
		if t.kind == "executableTarget" && f.Exists(t.folder) {
			f.Products = append(f.Products, runtimes.Product{Kind: executableKind, Name: t.name, Technology: swift.Technology, Paths: []string{t.folder}, At: runtimes.Location(t.at)})
		}
	}
}
